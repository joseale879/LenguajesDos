// "CLASE ABSTRACTA" simulada
class Vehiculo {
    encender() {
        throw new Error("Debe implementar el metodo  en la subclase.");
    }
}

// "INTERFAZ" simulada
const Conducible = {
    conducir() {
        throw new Error("Debe implementar conducir() en la clase.");
    }
};


// CLASE NORMAL
class Carro extends Vehiculo {

    constructor(marca, modelo) {
        super();
        this.marca = marca || null;
        this.modelo = modelo || null;
    }

    // Constructor copia simulado
    static copia(otro) {
        return new Carro(otro.marca, otro.modelo);
    }

    // Método propio
    mostrarDatos() {
        console.log(`Marca: ${this.marca}, Modelo: ${this.modelo}`);
    }
}


// MAIN
console.log("uso");

// CREACIÓN + INICIALIZACIÓN
let c1 = new Carro("Mazda");                   // constructor normal
let c2 = new Carro("Toyota", "Corolla");       // constructor “sobrecargado”
let c3 = Carro.copia(c1);                      // constructor copia
let c4 = new Carro();                          // sin parámetros

// USO
console.log("mostrar");
c1.mostrarDatos();
c2.mostrarDatos();
c3.mostrarDatos();
c4.mostrarDatos();


// DESTRUCCIÓN (solo referencia)
c1 = null;
c2 = null;
c3 = null;
c4 = null;

console.log("Objetos eliminados");
