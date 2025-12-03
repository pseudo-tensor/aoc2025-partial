package main

import (
	"os"
	"fmt"
	"bufio"
)

const SIZE = 200;
const LEN = 100;

func main() {
	part1();
}

func part1() {
	var sum = 0;
	var banks = getArray();
	for i := range SIZE {
		var bank = banks[i];
		var d1 uint8 = 0;
		var d0 uint8 = 0;
		var idx = 0;
		for j := range LEN-1 {
			var num = bank[j] - '0';
			if (num > d1) {
				d1 = num;
				idx = j;
			}
			if (num == 9) { break; }
		}
		for j := idx+1; j < LEN; j++ {
			var num = bank[j] - '0';
			if (num > d0) {
				d0 = num;
				idx = j;
			}
			if (num == 9) { break; }
		}
		sum += int(10*d1 + d0);
	}
	fmt.Print(sum);
}

func getArray() [SIZE]string {
	banks := [SIZE]string{}
    f, err := os.Open("banks.txt")
    if err != nil {
        fmt.Println(err)
    }
    
    r := bufio.NewReader(f)
	var i = 0;
	for {
	    line, err := r.ReadString('\n')
	    if err != nil {
	        break
	    }
	    banks[i] = line;
		i++;
	}
	defer f.Close()
	return banks;
}
