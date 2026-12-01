package utils

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/jpeg"
	"strings"

	"github.com/disintegration/imaging"
)

type ResizeMode string

const (
	ModeFit    ResizeMode = "fit"    // сохраняет пропорции, вписывая в рамку
	ModeResize ResizeMode = "resize" // жестко в указанный размер (без пропорций)
	ModeFill   ResizeMode = "fill"   // сохраняет пропорции + обрезает, чтобы было точно maxWidth x maxHeight
)

func ResizeImage(inputBase64 string, maxWidth, maxHeight int, mode ResizeMode, quality int) ([]byte, error) {
	commaIdx := strings.Index(inputBase64, ",")
	if commaIdx > 0 {
		inputBase64 = inputBase64[commaIdx+1:]
	}
	// Декодируем base64 в []byte
	data, err := base64.StdEncoding.DecodeString(inputBase64)
	if err != nil {
		return nil, err
	}

	// Декодируем картинку. imaging.Decode (в отличие от стандартного
	// image.Decode) с AutoOrientation читает EXIF-тег Orientation и
	// поворачивает пиксели по нему - камеры телефонов пишут пиксели "как
	// снял сенсор" и поворот хранят только в этом теге, который
	// стандартный декодер игнорирует. Без этого результат (новый JPEG,
	// перекодированный уже без EXIF) оставался перевёрнутым/повёрнутым.
	img, err := imaging.Decode(bytes.NewReader(data), imaging.AutoOrientation(true))
	if err != nil {
		return nil, err
	}

	// Проверяем размеры
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	// Если картинка меньше — всё равно перекодируем (а не возвращаем
	// исходные байты как есть), чтобы применить поворот по EXIF выше.
	if width <= maxWidth && height <= maxHeight {
		var buf bytes.Buffer
		if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: quality}); err != nil {
			return nil, err
		}
		return buf.Bytes(), nil
	}

	// Уменьшаем
	var resized image.Image
	switch mode {
	case ModeResize:
		resized = imaging.Resize(img, maxWidth, maxHeight, imaging.Lanczos)
	case ModeFill:
		resized = imaging.Fill(img, maxWidth, maxHeight, imaging.Center, imaging.Lanczos)
	default:
		resized = imaging.Fit(img, maxWidth, maxHeight, imaging.Lanczos)
	}

	// Кодируем обратно в JPEG (по умолчанию)
	var buf bytes.Buffer
	err = jpeg.Encode(&buf, resized, &jpeg.Options{Quality: quality})
	if err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}
