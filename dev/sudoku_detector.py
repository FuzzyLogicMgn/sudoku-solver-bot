import cv2
import numpy as np
import os
from os import listdir
from os.path import isfile, join
from pathlib import Path
import pytesseract


def preprocess_image_digit(image: np.ndarray) -> np.ndarray:    
    image = cv2.cvtColor(image, cv2.COLOR_BGR2GRAY)    
    _, image = cv2.threshold(image, 127, 255, cv2.THRESH_BINARY_INV + cv2.THRESH_OTSU)
    image = cv2.resize(image, (28,28))    
    return image

def denoise(thresh):
    kernel = cv2.getStructuringElement(cv2.MORPH_ELLIPSE, (3, 3))
    return cv2.morphologyEx(thresh, cv2.MORPH_OPEN, kernel)

def crop_borders(cell, margin=0.1):    
    h, w = cell.shape
    m_h, m_w = int(h * margin), int(w * margin)
    return cell[m_h:h-m_h, m_w:w-m_w]

def fill_borders(cell, margin=3):
    cell[ : margin, : ] = 0
    cell[-margin : , : ] = 0
    cell[ : , : margin] = 0
    cell[ : , -margin : ] = 0
    return cell


def get_max_comp_box(thresh, min_area=20):
    num_labels, labels, stats, _ = cv2.connectedComponentsWithStats(thresh)
    
    # Находим самый крупный компонент (не считая фон = 0)
    best_label = -1
    best_area = 0
    
    for i in range(1, num_labels):
        area = stats[i, cv2.CC_STAT_AREA]
        if area > min_area and area > best_area:
            best_area = area
            best_label = i
    
    if best_label == -1:
        return None  # цифры нет
    
    # Возвращаем bbox только крупнейшего компонента
    x = stats[best_label, cv2.CC_STAT_LEFT]
    y = stats[best_label, cv2.CC_STAT_TOP]
    w = stats[best_label, cv2.CC_STAT_WIDTH]
    h = stats[best_label, cv2.CC_STAT_HEIGHT]
    return x, y, w, h        

def sharpen(image):
    kernel = np.array([[0, -1,  0],
                   [-1, 5, -1],
                   [0, -1,  0]])
    sharpened = cv2.filter2D(image, -1, kernel)
    return sharpened

def unsharp_mask(img, blur_size=(5,5), strength=2):
    blurred = cv2.GaussianBlur(img, blur_size, 0)
    return cv2.addWeighted(img, 1 + strength, blurred, -strength, 0)

def enlarge_digit(image):    
    rect = get_max_comp_box(image)
    if rect is None:
        return None
    
    x, y, w, h = rect
    
    # Вырезаем только цифру с отступом
    pad = 2
    digit = image[max(0,y-pad):y+h+pad, max(0,x-pad):x+w+pad]

    target = (22, 22)
    tw, th = target
    h, w = digit.shape
    min_ratio = min(tw / w, th / h)    
    if min_ratio <= 1:
        return image
    
    new_size = (int(w * min_ratio), int(h * min_ratio))
    #print(digit.shape, new_size, min_ratio)
    
    # Resize с сохранением пропорций
    digit = cv2.resize(digit, new_size, cv2.INTER_AREA)
    
    # Помещаем по центру 28x28
    result = np.zeros((28, 28), dtype=np.uint8)
    dx = int((28 - new_size[0]) / 2)
    dy = int((28 - new_size[1]) / 2)
    
    result[dy:dy+new_size[1], dx:dx+new_size[0]] = digit

    #result = sharpen(result)

    return result


def parse_digit_mnist(net: cv2.dnn.Net, image: np.ndarray) -> int:        
    image = preprocess_image_digit(image)
    image = fill_borders(image)
    image = enlarge_digit(image)
    if image is None:
        return 0
    
    blob = cv2.dnn.blobFromImage(image, 1.0 / 255.0, (28, 28))
    net.setInput(blob)
    res = net.forward()    
    return int(np.argmax(res))


def preprocess_image_digit_pytesseract(image: np.ndarray) -> np.ndarray:    
    image = cv2.cvtColor(image, cv2.COLOR_BGR2GRAY)    
    _, image = cv2.threshold(image, 0, 255, cv2.THRESH_BINARY + cv2.THRESH_OTSU)
    image = cv2.resize(image, (28,28))
    return image    


def parse_digit_pytesseract(image) -> int:
    image = preprocess_image_digit_pytesseract(image)

    vals = []
    configs = [
        "-c tessedit_char_whitelist=0123456789 --psm 10"
        #"-l osd --psm 10 --oem 1",
        #"--psm 10 --oem 1",
    ]
    for config in configs:
        try:
            output = pytesseract.image_to_string(image, config=config).strip()
            val = int(output[:1])
            return val
        except ValueError:
            vals.append(0)

    return max(vals)


def preprocess_image(img: np.ndarray, processLines: bool = True) -> np.ndarray:
    """
    Подготавливает изображение для поиска контуров.
    Шаги: grayscale → размытие → адаптивная бинаризация → морфология.
    """
    # Переводим в оттенки серого
    gray = cv2.cvtColor(img, cv2.COLOR_BGR2GRAY)    

    # Размытие для подавления шума (ядро 5x5)
    blurred = cv2.GaussianBlur(gray, (3, 3), 0)

    # Адаптивная бинаризация: лучше справляется с неравномерным освещением,
    # чем обычный порог. blockSize=11 — размер окна, C=2 — вычитаемая константа.
    thresh = cv2.adaptiveThreshold(
        blurred, 255,
        cv2.ADAPTIVE_THRESH_GAUSSIAN_C,
        cv2.THRESH_BINARY_INV,
        blockSize=7, C=2
    )

    if not processLines:
        return thresh

    # Извлекаем горизонтальные линии
    h_kernel = cv2.getStructuringElement(cv2.MORPH_RECT, (25, 1))
    horizontal = cv2.morphologyEx(thresh, cv2.MORPH_OPEN, h_kernel)
    # Восстанавливаем разрывы вдоль направления линии
    horizontal = cv2.dilate(horizontal, cv2.getStructuringElement(cv2.MORPH_RECT, (5, 1)))
    horizontal = cv2.erode(horizontal, cv2.getStructuringElement(cv2.MORPH_RECT, (3, 1)))

    # Извлекаем вертикальные линии
    v_kernel = cv2.getStructuringElement(cv2.MORPH_RECT, (1, 25))
    vertical = cv2.morphologyEx(thresh, cv2.MORPH_OPEN, v_kernel)
    vertical = cv2.dilate(vertical, cv2.getStructuringElement(cv2.MORPH_RECT, (1, 5)))
    vertical = cv2.erode(vertical, cv2.getStructuringElement(cv2.MORPH_RECT, (1, 3)))

    grid = cv2.bitwise_or(horizontal, vertical)

    # Дополнительно замыкаем оставшиеся разрывы на пересечениях
    close_kernel = cv2.getStructuringElement(cv2.MORPH_RECT, (3, 3))
    grid = cv2.morphologyEx(grid, cv2.MORPH_CLOSE, close_kernel)

    return grid


def order_points(pts: np.ndarray) -> np.ndarray:
    """
    Упорядочивает 4 точки контура в порядке:
    [верхний-левый, верхний-правый, нижний-правый, нижний-левый].
    Это необходимо для корректного выравнивания перспективы.
    """
    pts = pts.reshape(4, 2).astype(np.float32)
    ordered = np.zeros((4, 2), dtype=np.float32)

    # Сумма координат: у верхнего-левого она минимальна, у нижнего-правого — максимальна
    s = pts.sum(axis=1)
    ordered[0] = pts[np.argmin(s)]   # верхний-левый
    ordered[2] = pts[np.argmax(s)]   # нижний-правый

    # Разность координат: у верхнего-правого минимальна (x большой, y малый)
    d = np.diff(pts, axis=1)
    ordered[1] = pts[np.argmin(d)]   # верхний-правый
    ordered[3] = pts[np.argmax(d)]   # нижний-левый

    return ordered


def warp_perspective(img: np.ndarray, corners: np.ndarray, output_size: int = 450) -> np.ndarray:
    """
    Выравнивает перспективу: трансформирует произвольный четырёхугольник
    в квадрат размером output_size x output_size.

    Это нужно, если судоку сфотографировано под углом.
    """
    ordered = order_points(corners)
    tl, tr, br, bl = ordered

    # Вычисляем ширину будущего изображения как максимум двух горизонтальных сторон
    width_top    = np.linalg.norm(tr - tl)
    width_bottom = np.linalg.norm(br - bl)
    width = int(max(width_top, width_bottom))

    # Вычисляем высоту как максимум двух вертикальных сторон
    height_left  = np.linalg.norm(bl - tl)
    height_right = np.linalg.norm(br - tr)
    height = int(max(height_left, height_right))

    # Используем квадратный размер (судоку квадратное)
    side = max(width, height, output_size)

    # Целевые точки: углы квадрата
    dst = np.array([
        [0,        0       ],
        [side - 1, 0       ],
        [side - 1, side - 1],
        [0,        side - 1],
    ], dtype=np.float32)

    # Матрица перспективного преобразования и применение
    M = cv2.getPerspectiveTransform(ordered, dst)
    warped = cv2.warpPerspective(img, M, (side, side))

    return warped


def find_sudoku_contour(processed: np.ndarray, original_area: int) -> np.ndarray | None:
    """
    Ищет контур судоку среди всех контуров изображения.
    Критерии: 4 угла, достаточно большая площадь, близкая к квадрату форма.

    Возвращает массив из 4 угловых точек или None, если не найдено.
    """
    contours, _ = cv2.findContours(
        processed, cv2.RETR_EXTERNAL, cv2.CHAIN_APPROX_SIMPLE
    )

    # Сортируем контуры по убыванию площади — судоку, как правило, самый большой объект
    contours = sorted(contours, key=cv2.contourArea, reverse=True)

    for cnt in contours:
        area = cv2.contourArea(cnt)

        # Игнорируем слишком маленькие контуры (менее 5% площади изображения)
        if area < original_area * 0.05:
            break  # Дальше контуры ещё меньше — прерываем

        # Аппроксимация контура многоугольником.
        # epsilon — точность аппроксимации (2% от периметра)
        peri = cv2.arcLength(cnt, True)
        approx = cv2.approxPolyDP(cnt, 0.02 * peri, True)

        # Судоку должно быть четырёхугольником
        if len(approx) != 4:
            continue

        # Дополнительная проверка: соотношение сторон близко к 1 (квадрат)
        x, y, w, h = cv2.boundingRect(approx)
        aspect_ratio = w / h
        if not (0.7 < aspect_ratio < 1.4):
            continue

        return approx.reshape(4, 2)

    return None


def find_sudoku_squares(processed: np.ndarray) -> list[np.ndarray] | None:    
    contours, _ = cv2.findContours(
        processed, cv2.RETR_LIST, cv2.CHAIN_APPROX_SIMPLE
    )
    
    # Сортируем контуры по убыванию площади — судоку, как правило, самый большой объект
    contours = sorted(contours, key=cv2.contourArea, reverse=True)
    h, w = processed.shape[:2]    
    expected_area = h * w / 81
    
    squares = []
    for cnt in contours:
        area = cv2.contourArea(cnt)
        area_ratio = area / expected_area

        if not(0.7 < area_ratio < 1.4):
            continue
        
        # Аппроксимация контура многоугольником.
        # epsilon — точность аппроксимации (2% от периметра)
        peri = cv2.arcLength(cnt, True)
        approx = cv2.approxPolyDP(cnt, 0.02 * peri, True)

        # Судоку должно быть четырёхугольником
        if len(approx) != 4:
            continue

        # Дополнительная проверка: соотношение сторон близко к 1 (квадрат)
        x, y, w, h = cv2.boundingRect(approx)
        aspect_ratio = w / h
        if not (0.7 < aspect_ratio < 1.4):
            continue

        squares.append(order_points(approx.reshape(4, 2)))
    
    #print(f"squares {len(squares)} countours {len(contours)}")
    half_square = w / 2
    squares = sorted(squares, key=lambda pt: pt[0][1] * half_square + pt[0][0])    

    return squares


def detect_sudoku(
    model_path: str,
    image_path: str,
    output_dir: str = ".",
    warp: bool = True,
    output_size: int = 450,
    debug: bool = False,
    verbose: bool = False
) -> dict:
    """
    Основная функция: находит судоку на изображении и (опционально) выравнивает его.

    Параметры:
        image_path  — путь к исходному изображению
        output_dir  — папка для сохранения результатов
        warp        — True: вернуть выровненное изображение; False: только bbox
        output_size — размер выходного квадрата при warp=True
        debug       — сохранить промежуточные изображения для отладки

    Возвращает словарь:
        {
          "corners": np.ndarray (4x2) — угловые точки в исходном изображении,
          "warped":  np.ndarray | None — выровненное изображение (если warp=True),
          "bbox":    (x, y, w, h)     — описывающий прямоугольник,
          "success": bool
        }
    """
    if verbose:
        print("Image", image_path)

    img = cv2.imread(image_path)
    if img is None:
        raise FileNotFoundError(f"Не удалось открыть изображение: {image_path}")

    h, w = img.shape[:2]
    original_area = h * w

    # --- Предобработка ---
    processed = preprocess_image(img, True)

    if debug:
        cv2.imwrite(f"{output_dir}/debug_preprocessed.png", processed)

    # --- Поиск контура судоку ---
    corners = find_sudoku_contour(processed, original_area)    

    if corners is None:
        print("⚠️  Судоку не найдено на изображении.")
        return {"corners": None, "warped": None, "bbox": None, "success": False}

    # --- Описывающий прямоугольник ---
    bbox = cv2.boundingRect(corners)  # (x, y, w, h)

    # --- Визуализация: рисуем найденный контур на копии ---
    if debug:
        result_img = img.copy()
        cv2.polylines(result_img, [corners.astype(np.int32)], isClosed=True,
                    color=(0, 255, 0), thickness=3)

        # Рисуем угловые точки
        for pt in corners:
            cv2.circle(result_img, tuple(pt.astype(int)), 8, (0, 0, 255), -1)

        output_path = Path(output_dir) / f"{Path(image_path).stem}_detected.png"
        cv2.imwrite(str(output_path), result_img)
        print(f"✅ Контур найден. Сохранено: {output_path}")

    # --- Выравнивание перспективы ---
    warped = None
    if warp:
        warped = warp_perspective(img, corners, output_size)
        if debug:
            warp_path = Path(output_dir) / f"{Path(image_path).stem}_warped.png"
            cv2.imwrite(str(warp_path), warped)
            print(f"✅ Выровненное судоку сохранено: {warp_path}")


    processed2 = preprocess_image(warped)
    if debug:
        processed_path = Path(output_dir) / f"{Path(image_path).stem}_processed.png"
        cv2.imwrite(str(processed_path), processed2)
    
    squares = find_sudoku_squares(processed2)

    if debug:
        result_img = warped.copy()
        for  corners in squares:
            cv2.polylines(result_img, [corners.astype(np.int32)], isClosed=True,
                    color=(0, 255, 0), thickness=3)
            #Рисуем угловые точки
            for pt in corners:
                cv2.circle(result_img, tuple(pt.astype(int)), 8, (0, 0, 255), -1)
        
        processed_path = Path(output_dir) / f"{Path(image_path).stem}_squares.png"
        cv2.imwrite(str(processed_path), result_img)

    if debug:
        corners = squares[0]
        output_path = Path(output_dir) / f"{Path(image_path).stem}_square.png"
        y1 = int(corners[0][1])
        y2 = int(corners[2][1])
        x1 = int(corners[0][0])
        x2 = int(corners[1][0])
        print(x1, x2, y1, y2)
        square_img = result_img[y1:y2, x1:x2]
        cv2.imwrite(str(output_path), square_img)

    
    sudoku = []
    line = []
    net = cv2.dnn.readNetFromONNX(model_path)
    saved_cnt = 0
    for idx, sq in enumerate(squares):
        if idx % 9 == 0:
            line = []
            sudoku.append(line)
        y1 = int(sq[0][1])
        y2 = int(sq[2][1])
        x1 = int(sq[0][0])
        x2 = int(sq[1][0])
        square_img = warped[y1:y2, x1:x2]
        digit = parse_digit_mnist(net, square_img)
        line.append(digit)
        if digit == 2:
            output_path = Path(output_dir) / f"digit_{digit}_{saved_cnt}_{Path(image_path).stem}.png"
            digit_img = enlarge_digit(fill_borders(preprocess_image_digit(square_img)))
            cv2.imwrite(str(output_path), digit_img)
            saved_cnt += 1

    sudoku_line = "".join(str(digit) for line in sudoku for digit in line).replace("0", ".")
    sudoku = np.matrix(sudoku)
    if verbose:
        print("Sudoku\n", sudoku)
        
    return {
        "corners": corners,   # 4 угловые точки (np.ndarray shape 4x2)
        "warped":  warped,    # выровненное изображение или None
        "bbox":    bbox,      # (x, y, w, h)
        "success": True,
        "sudoku_line": sudoku_line
    }



if __name__ == "__main__":
    import sys

    all_models = ["mnist-hgface.onnx", "mnist-12.onnx", "mnist-habr.onnx", "mnist-habr-fit.onnx", "pytesseract"]
    image_path = sys.argv[1] if len(sys.argv) > 1 else "sudoku.jpg"
    if os.path.isdir(image_path):
        for model_path in all_models[0:1]:
            images = [join(image_path, f) for f in listdir(image_path) if isfile(join(image_path, f))]
            wrong_guess = 0
            wrong_empty = 0
            right_guess = 0
            total_guess = 0
            for path in images:
                result = detect_sudoku(
                    model_path,
                    image_path=path,
                    output_dir=".",
                    warp=True,          # Выровнять перспективу
                    output_size=450,    # Размер выходного изображения (450x450 px)
                    debug=False,        # True — сохранить промежуточные шаги
                )
                
                ans_path = Path("solutions") / f"{Path(path).name}.txt"            
                expected_ans = ans_path.read_text().replace("\n", "")
                if "sudoku_line" in result:
                    actual_ans = result["sudoku_line"]                
                    wrong_empty += sum(1 for a, b in zip(expected_ans, actual_ans) if b == "." and a != b)
                    errors = sum(1 for a, b in zip(expected_ans, actual_ans) if a != b)
                    wrong_guess += errors
                    right_guess += sum(1 for a, b in zip(expected_ans, actual_ans) if a == b)
                    total_guess += 81
                    if 0 < errors :
                        errStr = ""
                        for a, b in zip(expected_ans, actual_ans):
                            if a != b:
                                errStr += f"{a}!={b} "
                        print(path, errStr)
                    
                
            print(f"{model_path} SCORE: {right_guess / total_guess}, EMPTY: {wrong_empty} WRONG: {wrong_guess}")

    else:
        result = detect_sudoku(
            "mnist-hgface.onnx",
            image_path=image_path,
            output_dir=".",
            warp=True,          # Выровнять перспективу
            output_size=450,    # Размер выходного изображения (450x450 px)
            debug=True,        # True — сохранить промежуточные шаги
        )
        if "sudoku_line" in result:
            print(result["sudoku_line"])

        if result["success"]:
            x, y, w, h = result["bbox"]
            print(f"Bbox: x={x}, y={y}, w={w}, h={h}")
            print(f"Углы:\n{result['corners']}")
