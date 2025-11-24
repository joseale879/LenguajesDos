package main

import "fmt"

// "CLASE ABSTRACTA" → interfaz en Go

type Dispositivo interface {
	Encender()
}

// INTERFAZ Conectable
type Conectable interface {
	ConectarInternet()
}


// CLASE NORMAL → struct Computador
type Computador struct {
	Marca string
	Ram   int
}


// "CONSTRUCTORES"

// Constructor NORMAL
func NewComputador(marca string) *Computador {
	return &Computador{
		Marca: marca,
	}
}

// Constructor SIN PARÁMETROS
func NewComputadorVacio() *Computador {
	return &Computador{}
}

// Constructor SOBRECARGADO
func NewComputadorCompleto(marca string, ram int) *Computador {
	return &Computador{
		Marca: marca,
		Ram:   ram,
	}
}

// Constructor COPIA
func CopiarComputador(pc *Computador) *Computador {
	if pc == nil {
		return &Computador{}
	}
	return &Computador{
		Marca: pc.Marca,
		Ram:   pc.Ram,
	}
}

// IMPLEMENTACIONES

// Método propio
func (c *Computador) MostrarDatos() {
	fmt.Printf("Marca: %s, RAM: %dGB\n", c.Marca, c.Ram)
}


// MAIN
func main() {

	// CREACIÓN + INICIALIZACIÓN
	pc1 := NewComputador("Dell")
	pc2 := NewComputadorCompleto("HP", 16)
	pc3 := CopiarComputador(pc1)
	pc4 := NewComputadorVacio()

	// USO
	fmt.Println("mostrar")
	pc1.MostrarDatos()
	pc2.MostrarDatos()
	pc3.MostrarDatos()
	pc4.MostrarDatos()

	// "DESTRUCCIÓN" → el GC de Go lo maneja
	pc1 = nil
	pc2 = nil
	pc3 = nil
	pc4 = nil
}
