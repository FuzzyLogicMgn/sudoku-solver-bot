package vision_opencv

import (
	"bytes"
	"flag"
	"fmt"
	"image"
	"image/color"
	"io"
	"log"
	"math"
	"os"
	"path"
	"sort"
	"strings"

	_ "embed"

	"gocv.io/x/gocv"
)

var imgExts = map[string]struct{}{".png": {}, ".jpg": {}, ".jpeg": {}, ".webp": {}}

func IsImgExt(ext string) bool {
	_, ok := imgExts[ext]
	return ok
}

type ParseResult struct {
	ImageId    string
	SudokuLine string
	squares    []gocv.PointVector
	gridImg    *gocv.Mat
}

func (pr ParseResult) Close() error {
	if pr.gridImg != nil {
		return pr.gridImg.Close()
	}
	return nil
}

var redColor = color.RGBA{0xff, 0x00, 0x00, 0xff}

//go:embed models/mnist-hgface.onnx
var mnistNNBytes []byte
var mnistNN *gocv.Net

func main() {
	defer func() {
		if mnistNN != nil {
			mnistNN.Close()
		}
	}()

	fmt.Printf("gocv version: %s\n", gocv.Version())
	fmt.Printf("opencv lib version: %s\n", gocv.OpenCVVersion())

	flag.Parse()

	imgPath := flag.Args()[0]
	sudokuLine, err := ParseSudokuImageToStr(imgPath, true)
	if err != nil {
		log.Fatalln(err)
	}
	log.Println("Sudoku line", sudokuLine)
}

func getOrInitMnistNN() *gocv.Net {
	if mnistNN == nil {
		nn, err := gocv.ReadNetFromONNXBytes(mnistNNBytes)
		if err != nil {
			log.Fatalln("cannot load mnist NN from bytes", err)
		}
		mnistNN = &nn
	}
	return mnistNN
}

func ParseSudokuImageToStr(imgPath string, debug bool) (string, error) {
	res, err := ParseSudokuImage(imgPath, debug)
	if err != nil {
		return "", err
	}
	defer res.Close()
	return res.SudokuLine, err
}

func ParseSudokuImage(imagePath string, debug bool) (ParseResult, error) {
	imageId := strings.ReplaceAll(path.Base(imagePath), ".", "_")
	bytes, err := os.ReadFile(imagePath)
	if err != nil {
		return ParseResult{}, err
	}
	return ParseSudokuImageBytes(bytes, imageId, debug)
}

func ParseSudokuImageBytes(imgBytes []byte, imageId string, debug bool) (ParseResult, error) {
	inputImg, err := gocv.IMDecode(imgBytes, gocv.IMReadAnyColor)
	if err != nil {
		return ParseResult{}, err
	}
	defer inputImg.Close()

	if inputImg.Empty() {
		return ParseResult{}, fmt.Errorf("cannot load image: %s", imageId)
	}

	gridContour, err := findGridContour(inputImg, imageId, debug)
	if err != nil {
		return ParseResult{}, err
	}
	if debug {
		imgRect := inputImg.Clone()
		defer imgRect.Close()
		if err := gocv.Polylines(&imgRect,
			gocv.NewPointsVectorFromPoints([][]image.Point{gridContour.ToPoints()}),
			true, redColor, 3); err != nil {
			return ParseResult{}, err
		}
		gocv.IMWrite(imageId+"_grid.png", imgRect)
	}

	gridImg := gocv.NewMat()
	if err := warpPerspective(inputImg, &gridImg, gridContour, 450); err != nil {
		return ParseResult{}, err
	}
	if debug {
		gocv.IMWrite(imageId+"_warped.png", gridImg)
	}

	// Use gocv.findCountrours to find squares on a grid.
	// Maybe it was easier just use approx. square size as (width/9, height/9)?
	squares, err := findSudokuSquares(gridImg, imageId, debug)
	if err != nil {
		return ParseResult{}, err
	}
	if len(squares) != 81 {
		if debug {
			for _, sq := range squares {
				if err := gocv.Polylines(&gridImg,
					gocv.NewPointsVectorFromPoints([][]image.Point{sq.ToPoints()}),
					true, redColor, 2); err != nil {
					return ParseResult{}, err
				}
			}
			gocv.IMWrite(imageId+"_squares.png", gridImg)
		}
		return ParseResult{}, fmt.Errorf("found wrong number of squares: %d", len(squares))
	}

	sudokuLine, err := parseDigitsFromGrid(gridImg, squares, imageId, debug)
	if err != nil {
		return ParseResult{}, err
	}

	return ParseResult{
		ImageId:    imageId,
		SudokuLine: sudokuLine,
		gridImg:    &gridImg,
		squares:    squares,
	}, nil
}

func parseDigitsFromGrid(gridImg gocv.Mat, squares []gocv.PointVector, imageId string, debug bool) (string, error) {
	processedImg := gocv.NewMat()
	defer processedImg.Close()
	if err := processImageSymbols(gridImg, &processedImg); err != nil {
		return "", err
	}

	squareImg := gocv.NewMat()
	defer squareImg.Close()
	net := getOrInitMnistNN()
	sudokuLineSb := strings.Builder{}
	for i, sq := range squares {
		sqRect := image.Rectangle{sq.At(0), sq.At(2)}
		isDigit, err := processSquareImage(&processedImg, sqRect, &squareImg)
		if err != nil {
			return "", err
		}

		digit := byte(10)
		if isDigit {
			digit = recognizeDigit(squareImg, net)
			sudokuLineSb.WriteByte('0' + digit)
		} else {
			sudokuLineSb.WriteRune('.')
		}

		if debug && digit == 1 {
			gocv.IMWrite(fmt.Sprintf(imageId+"_square_%d.png", i), squareImg)
		}
	}
	return sudokuLineSb.String(), nil
}

func WriteSolutionImage(result ParseResult, solution string, destFilePath string) error {
	err := makeSolutionImage(result, solution)
	if err != nil {
		return err
	}
	gocv.IMWrite(destFilePath, *result.gridImg)
	return nil
}

func MakeSolutionImageBytes(result ParseResult, solution string) (io.Reader, error) {
	err := makeSolutionImage(result, solution)
	if err != nil {
		return nil, err
	}

	b, err := gocv.IMEncode(gocv.PNGFileExt, *result.gridImg)
	if err != nil {
		return nil, err
	}
	defer b.Close()
	bufBytes := b.GetBytes()
	bCopy := make([]byte, len(bufBytes))
	copy(bCopy, bufBytes)
	return bytes.NewReader(bCopy), nil
}

func makeSolutionImage(result ParseResult, solution string) error {
	fontScale := float64(result.gridImg.Cols()) / 500.
	thickness := 3
	textSize := gocv.GetTextSize("9", gocv.FontHersheySimplex, fontScale, thickness)

	for sqNum, sqVal := range result.SudokuLine {
		if sqVal != '.' {
			continue
		}
		emptySq := result.squares[sqNum]

		sqRect := image.Rectangle{emptySq.At(0), emptySq.At(2)}
		dx := (sqRect.Dx() - textSize.X) / 2
		dy := textSize.Y + (sqRect.Dy()-textSize.Y)/2
		sqCoord := emptySq.At(0).Add(image.Point{dx, dy})

		digitStr := string(solution[sqNum])
		err := gocv.PutText(result.gridImg, digitStr, sqCoord, gocv.FontHersheySimplex, fontScale, redColor, thickness)
		if err != nil {
			return err
		}
	}
	return nil
}

func recognizeDigit(src gocv.Mat, net *gocv.Net) byte {
	blob := gocv.BlobFromImage(src, 1./255., image.Point{28, 28}, gocv.Scalar{}, false, false)
	defer blob.Close()
	net.SetInput(blob, "")
	res := net.Forward("")
	defer res.Close()

	dst := gocv.NewMat()
	defer dst.Close()
	if err := gocv.ReduceArgMax(res, &dst, 1, false); err != nil {
		log.Fatalln(err)
	}
	return dst.GetUCharAt(0, 0)
}

func processImageSymbols(src gocv.Mat, dst *gocv.Mat) (err error) {
	if err := gocv.CvtColor(src, dst, gocv.ColorBGRToGray); err != nil {
		return err
	}
	src = *dst

	gocv.Threshold(src, dst, 140, 255, gocv.ThresholdBinaryInv|gocv.ThresholdOtsu)
	src = *dst
	return nil
}

func processSquareImage(gridImg *gocv.Mat, sqRect image.Rectangle, dst *gocv.Mat) (isDigit bool, err error) {
	sqImg := gridImg.Region(sqRect)
	defer sqImg.Close()

	if err := gocv.Resize(sqImg, dst, image.Point{28, 28}, 0, 0, gocv.InterpolationLinear); err != nil {
		return false, err
	}

	fillBordersWithBlack(dst, 3)

	isDigit, digitBox := getDigitBox(*dst, 20)
	if isDigit {
		imgDigit := dst.Clone()
		defer imgDigit.Close()
		if err := enlargeDigitBox(imgDigit, dst, digitBox); err != nil {
			return isDigit, err
		}
	}

	return isDigit, nil
}

func fillBordersWithBlack(img *gocv.Mat, margin int) {
	for row := 0; row < img.Rows(); row++ {
		for col := 0; col < img.Cols(); col++ {
			if row < margin || (img.Rows()-margin <= row) ||
				col < margin || (img.Cols()-margin <= col) {
				img.SetUCharAt(row, col, 0)
			}
		}
	}
}

func getDigitBox(img gocv.Mat, min_area int) (bool, image.Rectangle) {
	labels := gocv.NewMat()
	defer labels.Close()
	stats := gocv.NewMat()
	defer stats.Close()
	centroids := gocv.NewMat()
	defer centroids.Close()
	labelCnt := gocv.ConnectedComponentsWithStats(img, &labels, &stats, &centroids)

	// Search for the largest element, 0 - background, skip it
	bestLabel := -1
	bestArea := 0
	for i := 1; i < labelCnt; i++ {
		area := int(stats.GetIntAt(i, int(gocv.CC_STAT_AREA)))
		if min_area < area && bestArea < area {
			bestArea = area
			bestLabel = i
		}
	}
	if bestLabel == -1 {
		return false, image.Rectangle{}
	}

	x0 := int(stats.GetIntAt(bestLabel, int(gocv.CC_STAT_LEFT)))
	y0 := int(stats.GetIntAt(bestLabel, int(gocv.CC_STAT_TOP)))
	w := int(stats.GetIntAt(bestLabel, int(gocv.CC_STAT_WIDTH)))
	h := int(stats.GetIntAt(bestLabel, int(gocv.CC_STAT_HEIGHT)))
	return true, image.Rect(x0, y0, x0+w, y0+h)
}

func enlargeDigitBox(src gocv.Mat, dst *gocv.Mat, digitBox image.Rectangle) error {
	pad := 2
	digitBoxPad := image.Rect(max(0, digitBox.Min.X-pad), max(0, digitBox.Min.Y-pad), digitBox.Max.X+pad, digitBox.Max.Y+pad)
	targetSide := 22.
	minRatio := min(targetSide/float64(digitBoxPad.Dx()), targetSide/float64(digitBoxPad.Dy()))
	if minRatio <= 1 {
		return src.CopyTo(dst)
	}

	newSize := image.Point{int(minRatio * float64(digitBoxPad.Dx())), int(minRatio * float64(digitBoxPad.Dy()))}
	imgDigit := src.Region(digitBoxPad)
	defer imgDigit.Close()
	if err := gocv.Resize(imgDigit, dst, newSize, 0, 0, gocv.InterpolationArea); err != nil {
		return err
	}

	imgCentered := gocv.NewMatWithSize(28, 28, gocv.MatTypeCV8U)
	defer imgCentered.Close()
	dx := int((28 - newSize.X) / 2)
	dy := int((28 - newSize.Y) / 2)
	for row := 0; row < dst.Rows(); row++ {
		for col := 0; col < dst.Cols(); col++ {
			imgCentered.SetUCharAt(dy+row, dx+col, dst.GetUCharAt(row, col))
		}
	}
	if err := imgCentered.CopyTo(dst); err != nil {
		return err
	}
	return nil
}

func processImageContours(src gocv.Mat, dst *gocv.Mat, connectLines bool) error {
	err := gocv.CvtColor(src, dst, gocv.ColorBGRToGray)
	if err != nil {
		return err
	}
	src = *dst

	if err = gocv.GaussianBlur(src, dst, image.Point{3, 3}, 0, 0, gocv.BorderDefault); err != nil {
		return err
	}
	src = *dst

	if err := gocv.AdaptiveThreshold(src, dst, 255, gocv.AdaptiveThresholdGaussian, gocv.ThresholdBinaryInv, 7, 2); err != nil {
		return err
	}
	src = *dst

	horizontal := gocv.NewMat()
	defer horizontal.Close()
	if err := processGridLines(src, &horizontal, true); err != nil {
		return err
	}

	vertical := gocv.NewMat()
	defer vertical.Close()
	if err := processGridLines(src, &vertical, false); err != nil {
		return err
	}

	if err := gocv.BitwiseOr(horizontal, vertical, dst); err != nil {
		return err
	}
	src = *dst

	if connectLines {
		closeKernel := gocv.GetStructuringElement(gocv.MorphRect, image.Point{3, 3})
		defer closeKernel.Close()
		if err := gocv.MorphologyEx(src, dst, gocv.MorphClose, closeKernel); err != nil {
			return err
		}
	}

	return nil
}

func processGridLines(img gocv.Mat, dst *gocv.Mat, horizontal bool) error {
	var morphSize, dialateSize, erodeSize image.Point
	if horizontal {
		morphSize = image.Point{25, 1}
		dialateSize = image.Point{5, 1}
		erodeSize = image.Point{3, 1}
	} else {
		morphSize = image.Point{1, 25}
		dialateSize = image.Point{1, 5}
		erodeSize = image.Point{1, 3}
	}

	morphKernel := gocv.GetStructuringElement(gocv.MorphRect, morphSize)
	defer morphKernel.Close()
	if err := gocv.MorphologyEx(img, dst, gocv.MorphOpen, morphKernel); err != nil {
		return err
	}
	img = *dst

	dialateKernel := gocv.GetStructuringElement(gocv.MorphRect, dialateSize)
	defer dialateKernel.Close()
	if err := gocv.Dilate(img, dst, dialateKernel); err != nil {
		return err
	}
	img = *dst

	erodeKernel := gocv.GetStructuringElement(gocv.MorphRect, erodeSize)
	defer erodeKernel.Close()
	if err := gocv.Erode(img, dst, erodeKernel); err != nil {
		return err
	}

	return nil
}

func findGridContour(inputImg gocv.Mat, imageId string, debug bool) (gocv.PointVector, error) {
	imgProcessed := gocv.NewMat()
	defer imgProcessed.Close()
	if err := processImageContours(inputImg, &imgProcessed, false); err != nil {
		return gocv.NewPointVector(), err
	}
	if debug {
		gocv.IMWrite(imageId+"_processed.png", imgProcessed)
	}

	contoursVector := gocv.FindContours(imgProcessed, gocv.RetrievalExternal, gocv.ChainApproxSimple)
	var contours []gocv.PointVector
	for i := 0; i < contoursVector.Size(); i++ {
		contours = append(contours, contoursVector.At(i))
	}

	sort.Slice(contours, func(i, j int) bool {
		return gocv.ContourArea(contours[i]) > gocv.ContourArea(contours[j])
	})

	for _, cnt := range contours {
		if ok, sq := filterContour(cnt, -1); ok {
			return sq, nil
		}
	}

	return gocv.NewPointVector(), fmt.Errorf("sudoku grid not found")
}

func findSudokuSquares(gridImg gocv.Mat, imageId string, debug bool) (squares []gocv.PointVector, err error) {
	gridContoursImg := gocv.NewMat()
	defer gridContoursImg.Close()

	if err := processImageContours(gridImg, &gridContoursImg, true); err != nil {
		return nil, err
	}
	if debug {
		gocv.IMWrite(imageId+"_warped_processed.png", gridContoursImg)
	}

	contours := gocv.FindContours(gridContoursImg, gocv.RetrievalList, gocv.ChainApproxSimple)
	squareArea := float64(gridContoursImg.Cols()*gridContoursImg.Rows()) / 81
	squareSide := math.Sqrt(squareArea)
	for i := 0; i < contours.Size(); i++ {
		cnt := contours.At(i)
		if ok, sq := filterContour(cnt, squareArea); ok {
			squares = append(squares, sq)
		}
	}

	// Sort by top left corner, right-left, top-bottom
	sort.Slice(squares, func(i, j int) bool {
		a := squares[i].At(0)
		b := squares[j].At(0)
		if math.Abs(float64(a.Y-b.Y)) < squareSide/2 {
			return a.X < b.X
		}
		return a.Y < b.Y
	})

	return squares, nil
}

func filterContour(cnt gocv.PointVector, expectedArea float64) (bool, gocv.PointVector) {
	if 0 < expectedArea {
		area := gocv.ContourArea(cnt)
		areaRatio := area / expectedArea
		if areaRatio < 0.7 || 1.4 < areaRatio {
			return false, gocv.NewPointVector()
		}
	}

	peri := gocv.ArcLength(cnt, true)
	approx := gocv.ApproxPolyDP(cnt, 0.02*peri, true)
	// Expect a rectangle
	if approx.Size() != 4 {
		return false, gocv.NewPointVector()
	}
	// Sides ratio must be close to 1 (a square)
	rect := gocv.BoundingRect(approx)
	aspect_ratio := float64(rect.Dx()) / float64(rect.Dy())
	if aspect_ratio < 0.7 || 1.4 < aspect_ratio {
		return false, gocv.NewPointVector()
	}
	return true, orderPointsClockwise(approx)
}

// Order countour points clockwise, starting from top-left:
// [top-left, top-right, bottom-right, bottom-left]
func orderPointsClockwise(points gocv.PointVector) gocv.PointVector {
	// top-left - min, bottom-right - max
	sumCoord := [4]int{}
	// bot-left - min, top-right - max
	diffCoord := [4]int{}
	for i := 0; i < points.Size(); i++ {
		sumCoord[i] = points.At(i).X + points.At(i).Y
		diffCoord[i] = points.At(i).X - points.At(i).Y
	}
	topLeft, botRight := getMinMax(sumCoord[:])
	botLeft, topRight := getMinMax(diffCoord[:])

	res := gocv.NewPointVector()
	res.Append(points.At(topLeft))
	res.Append(points.At(topRight))
	res.Append(points.At(botRight))
	res.Append(points.At(botLeft))

	return res
}

// Transform a rectange to a square
func warpPerspective(img gocv.Mat, warped *gocv.Mat, corners gocv.PointVector, output_size int) error {
	ordered := orderPointsClockwise(corners)
	tl := ordered.At(0)
	tr := ordered.At(1)
	br := ordered.At(2)
	bl := ordered.At(3)

	width_top := norm(tr.Sub(tl))
	width_bottom := norm(br.Sub(bl))
	width := int(max(width_top, width_bottom))

	height_left := norm(bl.Sub(tl))
	height_right := norm(br.Sub(tr))
	height := int(max(height_left, height_right))

	squareSide := max(width, height, output_size)

	dst := gocv.NewPointVector()
	dst.Append(image.Point{0, 0})
	dst.Append(image.Point{squareSide - 1, 0})
	dst.Append(image.Point{squareSide - 1, squareSide - 1})
	dst.Append(image.Point{0, squareSide - 1})
	M := gocv.GetPerspectiveTransform(ordered, dst)
	defer M.Close()

	if err := gocv.WarpPerspective(img, warped, M, image.Point{squareSide, squareSide}); err != nil {
		return err
	}
	return nil
}

func getMinMax(arr []int) (int, int) {
	if len(arr) == 0 {
		log.Fatalln("cannot get min/max of empty array")
	}
	minVal := arr[0]
	maxVal := arr[0]
	min := 0
	max := 0
	for i := 1; i < len(arr); i++ {
		if arr[i] < minVal {
			minVal = arr[i]
			min = i
		}
		if maxVal < arr[i] {
			maxVal = arr[i]
			max = i
		}
	}
	return min, max
}

func norm(x image.Point) float64 {
	return math.Sqrt(float64(x.X*x.X + x.Y*x.Y))
}
