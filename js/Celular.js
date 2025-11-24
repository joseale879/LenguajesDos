// "CLASE ABSTRACTA" simulada
class DispositivoMovil {
    encender() {
        throw new Error("Debe implementar encender() la subclase.");
    }
}

// "INTERFAZ" simulada
const Comunicable = {
    llamar() {
        throw new Error("Debe implementar llamar()  la clase.");
    }
};


// CLASE NORMAL
class Celular extends DispositivoMovil {

    constructor(marca, modelo) {
        super();
        this.marca = marca || null;
        this.modelo = modelo || null;
    }

    // Constructor copia (simulado)
    static copia(otro) {
        return new Celular(otro.marca, otro.modelo);
    }


    // Método propio
    mostrarDatos() {
        console.log(`Marca: ${this.marca}, Modelo: ${this.modelo}`);
    }
}


// MAIN
console.log("uso");

// CREACIÓN + INICIALIZACIÓN
let cel1 = new Celular("Samsung");            // constructor normal
let cel2 = new Celular("iPhone", "12 Pro");   // constructor sobrecargado
let cel3 = Celular.copia(cel1);               // constructor copia
let cel4 = new Celular();                     // sin parámetros

// USO
console.log("celular");
cel1.mostrarDatos();
cel2.mostrarDatos();
cel3.mostrarDatos();
cel4.mostrarDatos();


// DESTRUCCIÓN (solo eliminar referencia)
cel1 = null;
cel2 = null;
cel3 = null;
cel4 = null;

console.log("Objetos eliminados");
