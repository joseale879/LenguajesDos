// "CLASE ABSTRACTA" simulada
class SerVivo {
    saludar() {
        throw new Error("Debe implementar saludar() en la subclase.");
    }
}

// "INTERFAZ" simulada
const Trabajador = {
    trabajar() {
        throw new Error("Debe implementar trabajar() en la clase.");
    }
};


// CLASE NORMAL
class Persona extends SerVivo {

    constructor(nombre, edad) {
        super();
        this.nombre = nombre || null;
        this.edad = edad || 0;
    }

    // Constructor copia simulado
    static copia(otra) {
        return new Persona(otra.nombre, otra.edad);
    }

    // Método propio
    mostrarDatos() {
        console.log(`Nombre: ${this.nombre}, Edad: ${this.edad}`);
    }
}


// MAIN
console.log("uso");

// CREACIÓN + INICIALIZACIÓN
let p1 = new Persona("Carlos");         // constructor normal
let p2 = new Persona("Ana", 25);        // constructor sobrecargado
let p3 = Persona.copia(p1);             // constructor copia
let p4 = new Persona();                 // sin parámetros

// USO
console.log("mostrar");
p1.mostrarDatos();
p2.mostrarDatos();
p3.mostrarDatos();
p4.mostrarDatos();



// DESTRUCCIÓN (solo referencias)
p1 = null;
p2 = null;
p3 = null;
p4 = null;

console.log("Objetos eliminados");
