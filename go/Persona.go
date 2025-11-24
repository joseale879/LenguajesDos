package main

import "fmt"

// "CLASE ABSTRACTA" → interfaz en Go
type SerVivo interface {
	Saludar()
}

// INTERFAZ Trabajador
type Trabajador interface {
	Trabajar()
}

// CLASE NORMAL → struct Persona
type Persona struct {
	Nombre string
	Edad   int
}

// "CONSTRUCTORES"

// Constructor NORMAL
func NewPersona(nombre string) *Persona {
	return &Persona{
		Nombre: nombre,
		Edad:   0,
	}
}

// Constructor SIN PARÁMETROS
func NewPersonaVacia() *Persona {
	return &Persona{}
}

// Constructor SOBRECARGADO
func NewPersonaCompleta(nombre string, edad int) *Persona {
	return &Persona{
		Nombre: nombre,
		Edad:   edad,
	}
}

// Constructor COPIA
func CopiarPersona(p *Persona) *Persona {
	if p == nil {
		return &Persona{}
	}
	return &Persona{
		Nombre: p.Nombre,
		Edad:   p.Edad,
	}
}

// IMPLEMENTACIONES

// Método propio
func (p *Persona) MostrarDatos() {
	fmt.Printf("Nombre: %s, Edad: %d\n", p.Nombre, p.Edad)
}

// MAIN
func main() {

	// CREACIÓN + INICIALIZACIÓN
	p1 := NewPersona("Carlos")
	p2 := NewPersonaCompleta("Ana", 25)
	p3 := CopiarPersona(p1)
	p4 := NewPersonaVacia()

	// USO
	fmt.Println("mostrar")
	p1.MostrarDatos()
	p2.MostrarDatos()
	p3.MostrarDatos()
	p4.MostrarDatos()

	// "DESTRUCCIÓN" → Go lo maneja solo
	p1 = nil
	p2 = nil
	p3 = nil
	p4 = nil
}
