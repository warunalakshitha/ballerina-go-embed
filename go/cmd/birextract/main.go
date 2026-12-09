// Command birextract copies the compiled Ballerina program (BIR) out of an
// executable made by `bal build` (Ballerina Nutcracker 0.7.0):
//
//	go run ./cmd/birextract <bal build output> <program.bir>
//
// bal build stores the BIR in a section of the executable; the section
// names below match the ones bal 0.7.0 writes.
package main

import (
	"debug/elf"
	"debug/macho"
	"debug/pe"
	"fmt"
	"log"
	"os"
)

func main() {
	if len(os.Args) != 3 {
		log.Fatal("usage: birextract <bal build output> <program.bir>")
	}
	payload, err := extract(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(os.Args[2], payload, 0o644); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("birextract: wrote %d bytes to %s\n", len(payload), os.Args[2])
}

func extract(exe string) ([]byte, error) {
	if f, err := macho.Open(exe); err == nil {
		defer f.Close()
		for _, s := range f.Sections {
			if s.Seg == "__BALEXE" && s.Name == "__payload" {
				return s.Data()
			}
		}
	} else if f, err := elf.Open(exe); err == nil {
		defer f.Close()
		if s := f.Section(".balexe.payload"); s != nil {
			return s.Data()
		}
	} else if f, err := pe.Open(exe); err == nil {
		defer f.Close()
		if s := f.Section(".balexe"); s != nil {
			data, err := s.Data()
			if err != nil {
				return nil, err
			}
			return data[:s.VirtualSize], nil // Data() is padded to FileAlignment
		}
	} else {
		return nil, fmt.Errorf("%s is not a Mach-O, ELF or PE executable", exe)
	}
	return nil, fmt.Errorf("%s has no embedded Ballerina program; was it made by bal build?", exe)
}
