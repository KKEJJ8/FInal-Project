package main

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"math"
	"net/http"
	"os"
	"strconv"

	"github.com/nfnt/resize"
	"github.com/rs/cors"
)

var ASCIIbyBrightness string = ".'^,:;Il!i><~+_-?][}{1)(|/tfjrxnuvczXYUJCLQ0OZmwqpdbkhao*#MW&8%B@$"

type PixelColor struct {
	R int
	G int
	B int
}

type ColorfulAscii struct {
	Ascii string
	Color PixelColor
}

type Image struct {
	Image string  `json:"image"`
	Color [][]int `json:"color"`
}

//My Backend
//This is my http server on Go that has one main API endpoint post/get/image.
//Server gets image file or link to image. decreases it, and turns every pixel to Ascii symbol, and returns it as a rusult in JSON.
//And also every pixel has it own rgb color




//How server starts
func main() {
	mux := http.NewServeMux() //i created router
	handler := cors.New(cors.Options{
		AllowedOrigins: []string{"*"}, // everybody can visit and use
		AllowedMethods: []string{"GET", "POST", "OPTIONS"}, // they could do GET or POST requests
		AllowedHeaders: []string{"Content-Type", "Authorization"}, //headers
	}).Handler(mux)

	mux.HandleFunc("/image", func(res http.ResponseWriter, req *http.Request) { // if somebody visit to localhost:3000/image
		resolution, err := strconv.Atoi(req.FormValue("resolution")) // we get resolution from form
		if err != nil {
			fmt.Printf("Resolution error: \"%s\"\n", err)
			res.WriteHeader(http.StatusBadRequest)
			return
		}

		brightness, err := strconv.ParseFloat(req.FormValue("brightness"), 64) // we get brightnes from form
		if err != nil {
			fmt.Printf("Brightness error: \"%s\"\n", err)
			res.WriteHeader(http.StatusBadRequest)
			return
		}

		var img image.Image
		var dataError error

		image.RegisterFormat("jpeg", "\xff\xd8", jpeg.Decode, jpeg.DecodeConfig)
		image.RegisterFormat("png", "\x89PNG\r\n\x1a\n", png.Decode, png.DecodeConfig)

        // we check if form is file or link
		if req.FormValue("isFile") == "true" {
			file, _, err := req.FormFile("image")// get file from form
			if err != nil {
				fmt.Printf("File error: \"%s\"\n", err)
				res.WriteHeader(http.StatusBadRequest)
				return
			}
			img, _, dataError = image.Decode(file)// we decode file
			if dataError != nil {
				fmt.Println("Error: Image could not be decoded")
				res.WriteHeader(http.StatusBadRequest)
				return
			}
		} else {
			imageResponse, err := http.Get(req.FormValue("link")) // we get file from link
			if err != nil || imageResponse.StatusCode == 201 {
				fmt.Println("Problem")
				res.WriteHeader(http.StatusBadRequest)
				return
			}
			defer imageResponse.Body.Close()
			img, _, dataError = image.Decode(imageResponse.Body) // we decode file
			if dataError != nil {
				fmt.Println("Error: Image could not be decoded")
				res.WriteHeader(http.StatusBadRequest)
				return
			}
		}

		data, err := json.Marshal(ProcessImage(img, Limit(resolution, 1000, 1), brightness)) // we make ascii from image
		if err != nil {
			fmt.Printf("Data error: \"%s\"\n", err)
			res.WriteHeader(http.StatusBadRequest)
			return
		}
		res.Write(data)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	if err := http.ListenAndServe("0.0.0.0:"+port, handler); err != nil {
		fmt.Println(err.Error())
	}

}

func ProcessImage(img image.Image, resolution int, brightness float64) []ColorfulAscii {
	bounds := img.Bounds()// get image height and width
	width, height := bounds.Max.X, bounds.Max.Y// save image height and width
	ratio := float64(height) / float64(width)// get image aspect ration
	width = resolution// set image width to our resolution
	height = int(float64(float64(width)/1.5) * float64(ratio))// adjust height to fit
	result := make([]ColorfulAscii, width*height)// we create store to store image data

	img = resize.Resize(uint(width), uint(height), img, resize.Lanczos3)// we resize image
	// we check every pixel of the image
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			pixel := color.RGBAModel.Convert(img.At(x, y)).(color.RGBA) // get pixel rgb
			r := float64(pixel.R)
			g := float64(pixel.G)
			b := float64(pixel.B)
			//Creat colorful Ascii from pixels
			item := ColorfulAscii{Ascii: string(ASCIIbyBrightness[int(math.Round((float64(Limit(int(((r+g+b)/3)*brightness), 255, 1))/255)*float64(len(ASCIIbyBrightness)-1)))]), Color: PixelColor{R: Limit(int(r*brightness), 255, 0), G: Limit(int(g*brightness), 255, 0), B: Limit(int(b*brightness), 255, 0)}}
			result = append(result, item)
		}
		result = append(result, ColorfulAscii{Ascii: string("enter"), Color: PixelColor{R: int(0), G: int(0), B: int(0)}})
	}
	return result
}

func Limit(value int, maxValue int, minValue int) int {
	if value >= maxValue {
		return maxValue
	}
	if value <= minValue {
		return minValue
	}
	return value
}
