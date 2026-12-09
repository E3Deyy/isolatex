package main

import (
	"bytes"   //manejar troszos de memoria cruda
	"fmt"     //imprimir un valor pero en estilos y ya formateado
	"os/exec" // Lanzar programas externos del SO
)

func main() {
	cmd := exec.Command("echo", "hola") // := (se define como), y el exec.command hace una estrictira en memoria donde busca el programa echo en el sys y le pasa el argumento "hola"
	var stdout bytes.Buffer
	cmd.Stdout = &stdout

	err := cmd.Run()
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	fmt.Printf("salida: %q\n", stdout.String())
	fmt.Println("código de salida:", cmd.ProcessState.ExitCode())
}
