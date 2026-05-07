package main

import (
	"image"
	"image/png"
	"log"
	"os"

	"golang.org/x/image/bmp"
	_ "golang.org/x/image/bmp"
)

var names = [7][4]string{
	{"40000000008523970", "40000000006967377", "40000000006768821", "40000000006774411"},
	{"40000000007063783", "40000000006894029", "40000000006871524", "40000000007718446"},
	{"40000000006075932", "40000000007975872", "40000000008420239", "40000000008082185"},
	{"40000000006167212", "40000000007110352", "40000000006117364", "40000000008021682"},
	{"40000000006139104", "40000000008324772", "40000000007445453", "40000000007491666"},
	{"40000000006350487", "40000000007241720", "40000000006775762", "40000000006468644"},
	{"40000000006762703", "40000000006358889", "40000000006348600", "40000000006580015"},
}

func main() {
	// Открытие исходного файла
	file, err := os.Open("input.png")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	// Декодирование PNG
	img, err := png.Decode(file)
	if err != nil {
		log.Fatal(err)
	}

	// Проверка размеров
	bounds := img.Bounds()
	if bounds.Dx() != 4368 || bounds.Dy() != 3216 {
		log.Fatal("Неверные размеры изображения")
	}

	// Создание частей
	for col := 0; col < 7; col++ {
		for row := 0; row < 4; row++ {
			// Расчет области
			x0 := col * 624
			y0 := row * 804
			//newRect := image.Rect(x0, y0, x0+624, y0+804)

			// Создание нового изображения
			newImg := image.NewRGBA(image.Rect(0, 0, 624, 804))
			for y := 0; y < 804; y++ {
				for x := 0; x < 624; x++ {
					newImg.Set(x, y, img.At(x0+x, y0+y))
				}
			}

			// Сохранение в BMP
			fileName := names[col][row] + ".bmp"
			f, err := os.Create(fileName)
			if err != nil {
				log.Printf("Ошибка создания файла %s: %v", fileName, err)
				continue
			}

			if err := bmp.Encode(f, newImg); err != nil {
				f.Close()
				log.Printf("Ошибка сохранения %s: %v", fileName, err)
				continue
			}
			f.Close()
		}
	}
}
