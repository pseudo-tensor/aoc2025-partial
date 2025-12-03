package main

import (
	"os"
	"fmt"
	"bufio"
)

const SIZE = 200;
const LEN = 100;
const DIGITS = 12;

func main() {
	fmt.Print("part 1 output: ");
	part1();
	fmt.Print("\npart 2 output: ");
	part2();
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

func part2() {
	var sum = 0;
	var banks = getArray();
	for i := range SIZE {
		var bank = banks[i];
		var idx = -1;
		d := [DIGITS]uint8{};
		for iter := DIGITS-1; iter >= 0; iter-- {
			for j := idx+1; j < LEN-iter; j++ {
				var num = bank[j] - '0';
				if (num > d[DIGITS-iter-1]) {
					d[DIGITS-iter-1] = num;
					idx = j;
				}
				if (num == 9) { break; }
			}
		}
		var tempsum = 0;
		for j := range DIGITS {
			tempsum = 10*tempsum + int(d[j]);
		}
		sum += tempsum;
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
