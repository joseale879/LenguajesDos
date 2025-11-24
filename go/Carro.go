package main

import "fmt"

// "CLASE ABSTRACTA": en Go se simula con interfaz
type Vehiculo interface {
	Encender()
}


// INTERFAZ Conducible
type Conducible interface {
	Conducir()
}

// CLASE NORMAL → struct Carro
type Carro struct {
	Marca  string
	Modelo string
}

// "CONSTRUCTORES"

// Constructor NORMAL
func NewCarro(marca string) *Carro {
	return &Carro{
		Marca: marca,
	}
}

// Constructor SIN PARÁMETROS
func NewCarroVacio() *Carro {
	return &Carro{}
}

// Constructor SOBRECARGADO
func NewCarroCompleto(marca, modelo string) *Carro {
	return &Carro{
		Marca:  marca,
		Modelo: modelo,
	}
}

// Constructor COPIA
func CopiarCarro(c *Carro) *Carro {
	if c == nil {
		return &Carro{}
	}
	return &Carro{
		Marca:  c.Marca,
		Modelo: c.Modelo,
	}
}

// IMPLEMENTACIONES


// Método propio
func (c *Carro) MostrarDatos() {
	fmt.Printf("Marca: %s, Modelo: %s\n", c.Marca, c.Modelo)
}

// MAIN

func main() {

	// CREACIÓN + INICIALIZACIÓN
	c1 := NewCarro("Mazda")
	c2 := NewCarroCompleto("Toyota", "Corolla")
	c3 := CopiarCarro(c1)
	c4 := NewCarroVacio()

	// USO
	fmt.Println("mostrar")
	c1.MostrarDatos()
	c2.MostrarDatos()
	c3.MostrarDatos()
	c4.MostrarDatos()

	// "DESTRUCCIÓN": el GC de Go lo maneja
	c1 = nil
	c2 = nil
	c3 = nil
	c4 = nil
}
