package main

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
	"github.com/gookit/color"
)

func GetMD5Hash(text string) string {
	hasher := md5.New()
	hasher.Write([]byte(text))
	return hex.EncodeToString(hasher.Sum(nil))
}

func shapeMaker(bodyPart string) [][]bool {
	tmpMatrix := make([][]bool, 5)
	for i := 0; i < 5; i++ {
		tmpMatrix[i] = make([]bool, 5)
	}

	hexMap := map[string]int{
		"0": 0,
		"1": 1,
		"2": 2,
		"3": 3,
		"4": 4,
		"5": 5,
		"6": 6,
		"7": 7,
		"8": 8,
		"9": 9,
		"a": 10,
		"b": 11,
		"c": 12,
		"d": 13,
		"e": 14,
		"f": 15,
	}

	tmpArray := make([]bool, 15)
	for i := 0; i < 15; i++ {
		ch := string(bodyPart[i])
		tmpArray[i] = hexMap[ch]%2 == 0
	}

	// fmt.Println(tmpArray)

	tmpMatrix[:][2] = tmpArray[0:5]
	tmpMatrix[:][1] = tmpArray[5:10]
	tmpMatrix[:][0] = tmpArray[10:15]
	tmpMatrix[:][3] = tmpMatrix[:][1]
	tmpMatrix[:][4] = tmpMatrix[:][0]

	matrix := make([][]bool, 5)
	for i := 0; i < 5; i++ {
		matrix[i] = make([]bool, 5)
		for j := 0; j < 5; j++ {
			matrix[i][j] = tmpMatrix[j][i]
		}
	}

	return matrix
}

func hexstr2dec(hexStr string) int {

	hexMap := map[string]int{
		"0": 0,
		"1": 1,
		"2": 2,
		"3": 3,
		"4": 4,
		"5": 5,
		"6": 6,
		"7": 7,
		"8": 8,
		"9": 9,
		"a": 10,
		"b": 11,
		"c": 12,
		"d": 13,
		"e": 14,
		"f": 15,
	}
	ln := len(hexStr)
	elements := make([]int, ln)
	for i := 0; i < ln; i++ {
		elements[i] = hexMap[string(hexStr[i])]
	}
	ans := 0
	if ln == 3 {
		ans = elements[0]*256 + elements[1]*16 + elements[2]
	} else if ln == 2 {
		ans = elements[0]*16 + elements[1]
	} else {
		return -1
	}
	return ans

}

func matrixPrint(matrix [][]bool, rgb []uint8) {

	color.White.Println("██████████████")
	for i:=0 ; i<5 ; i++ {
		color.White.Print("██")
		for j:=0 ; j<5 ; j++ {
			if matrix[i][j] {
				color.RGBFromSlice(rgb).Print("██")
			}else{
				// fmt.Print("  ")
				color.White.Print("██")
			}
		}
		color.White.Println("██")
	}
	color.White.Println("██████████████")

}

func calcRGB(huePart, satPart, ligPart string) []uint8 {

		tmp := float64(hexstr2dec(huePart)) //! 3157
	hue := (tmp / 4095) * 360           //* 0 -> 360

	tmp = float64(hexstr2dec(satPart)) //! 243
	satu := (tmp / 255) * 20           //? 0 -> 20
	satu = 65 - satu                   //* 45 -> 65

	tmp = float64(hexstr2dec(ligPart)) //! 00
	lig := (tmp / 255) * 20            //? 0 -> 20
	lig = 75 - lig                     //* 55 -> 75

	rgb := color.HslIntToRgb(int(hue), int(satu), int(lig))

	return rgb
}

func main() {

	//& input manager
	var text string
    texts := os.Args[1:]
	ln := len(texts)
	if ln < 1 {
		fmt.Println("[!] Did you forget sth?")
		return
	}else {
		text = strings.Join(texts, " ")
	}

	//& lets hash and kill
	hash := GetMD5Hash(text)
	fmt.Println("TEXT: '"+text+"'")

	bodyPart := hash[:15]
	huePart := hash[25:28]
	satPart := hash[28:30]
	ligPart := hash[30:32]

	// & body part
	matrix := shapeMaker(bodyPart)

	// & hsl color part
	rgb := calcRGB(huePart, satPart, ligPart)
	matrixPrint(matrix, rgb)

}
