package main

import (
	"fmt"
	"os"
	"tpu/src/assembler"
	"tpu/src/tpu"
)

func main() {
	if len(os.Args) < 2 {
		 os.Exit(1)
	}

	src, err := os.ReadFile(os.Args[1])
	if err != nil {
		 fmt.Println("failed to read file:", err)
		 os.Exit(1)
	}

	lines := assembler.Tokenize(string(src))
	labels := assembler.ResolveLabels(lines)
	program, err := assembler.Assemble(lines, labels)
	
	if err != nil {
		 fmt.Println("assembly error:", err)
		 os.Exit(1)
	}

	cpu := tpu.NewTPU()
	copy(cpu.Memory[:], program)

	cpu.Memory[0x60] = 10
	cpu.Memory[0x61] = '+'
	cpu.Memory[0x62] = 20

	fmt.Printf("Program size: %d\n", len(program))
	fmt.Printf("Memory[0:16]: % X\n", cpu.Memory[:16])

	cpu.Run()

	fmt.Printf("Generated: % X\n", cpu.Memory[0x40:0x4B])
}