package main

import "fmt"

// "CLASE ABSTRACTA": en Go no existen,
// así que usamos una interfaz para representar
// el comportamiento obligatorio.
type SerVivo interface {
	HacerSonido()
}

// INTERFAZ Movible
type Movible interface {
	Moverse()
}

// CLASE NORMAL: Animal
type Animal struct {
	Especie string
	Edad    int
}

// "Constructores"
// (Go no tiene constructores, pero se simulan
// con funciones que devuelven un struct)

// Constructor normal
func NewAnimal(especie string) *Animal {
	return &Animal{Especie: especie}
}

// Constructor sin parámetros
func NewAnimalVacio() *Animal {
	return &Animal{}
}

// Constructor sobrecargado
func NewAnimalCompleto(especie string, edad int) *Animal {
	return &Animal{Especie: especie, Edad: edad}
}

// Constructor copia
func CopiarAnimal(a *Animal) *Animal {
	if a == nil {
		return &Animal{}
	}
	return &Animal{
		Especie: a.Especie,
		Edad:    a.Edad,
	}
}

// Implementaciones de métodos


// Método propio
func (a *Animal) MostrarDatos() {
	fmt.Printf("Especie: %s, Edad: %d\n", a.Especie, a.Edad)
}


// MAIN
func main() {

	// CICLO DE VIDA

	// CREACIÓN + INICIALIZACIÓN
	a1 := NewAnimal("Perro")
	a2 := NewAnimalCompleto("Gato", 3)
	a3 := CopiarAnimal(a1)
	a4 := NewAnimalVacio()

	// USO
	fmt.Println("mostrar")
	a1.MostrarDatos()
	a2.MostrarDatos()
	a3.MostrarDatos()
	a4.MostrarDatos()

	// "DESTRUCCIÓN"
	// Go maneja garbage collector, simplemente quitamos referencias
	a1 = nil
	a2 = nil
	a3 = nil
	a4 = nil
}
