package main

import "fmt"

// "CLASE ABSTRACTA": en Go se representa con una interfaz
type DispositivoMovil interface {
	Encender()
}

// INTERFAZ Comunicable
type Comunicable interface {
	Llamar()
}


// CLASE NORMAL → struct Celular
type Celular struct {
	Marca  string
	Model  string
}

// "CONSTRUCTORES"

// Constructor NORMAL
func NewCelular(marca string) *Celular {
	return &Celular{
		Marca: marca,
	}
}

// Constructor SIN PARÁMETROS
func NewCelularVacio() *Celular {
	return &Celular{}
}

// Constructor SOBRECARGADO
func NewCelularCompleto(marca, modelo string) *Celular {
	return &Celular{
		Marca: marca,
		Model: modelo,
	}
}

// Constructor COPIA
func CopiarCelular(c *Celular) *Celular {
	if c == nil {
		return &Celular{}
	}
	return &Celular{
		Marca: c.Marca,
		Model: c.Model,
	}
}

// IMPLEMENTACIONES

// Método propio
func (c *Celular) MostrarDatos() {
	fmt.Printf("Marca: %s, Modelo: %s\n", c.Marca, c.Model)
}

// MAIN
func main() {

	// CREACIÓN + INICIALIZACIÓN
	cel1 := NewCelular("Samsung")
	cel2 := NewCelularCompleto("iPhone", "12 Pro")
	cel3 := CopiarCelular(cel1)
	cel4 := NewCelularVacio()

	// USO
	fmt.Println("celular")
	cel1.MostrarDatos()
	cel2.MostrarDatos()
	cel3.MostrarDatos()
	cel4.MostrarDatos()

	// "DESTRUCCIÓN" → Go lo maneja con GC
	cel1 = nil
	cel2 = nil
	cel3 = nil
	cel4 = nil
}
