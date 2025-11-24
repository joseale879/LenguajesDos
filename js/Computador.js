// "CLASE ABSTRACTA" simulada
class Dispositivo {
    encender() {
        throw new Error("Debe implementar encender() en la subclase.");
    }
}

// "INTERFAZ" simulada
const Conectable = {
    conectarInternet() {
        throw new Error("Debe implementar conectarInternet() en la clase.");
    }
};


// CLASE NORMAL
class Computador extends Dispositivo {

    constructor(marca, ram) {
        super();
        this.marca = marca || null;
        this.ram = ram || 0;
    }

    // Constructor copia simulado
    static copia(otro) {
        return new Computador(otro.marca, otro.ram);
    }


    // Método propio
    mostrarDatos() {
        console.log(`Marca: ${this.marca}, RAM: ${this.ram}GB`);
    }
}


// MAIN
console.log("uso");

// CREACIÓN + INICIALIZACIÓN
let pc1 = new Computador("Dell");          // constructor normal
let pc2 = new Computador("HP", 16);        // constructor sobrecargado
let pc3 = Computador.copia(pc1);           // constructor copia
let pc4 = new Computador();                // sin parámetros

// USO
console.log("mostrar");
pc1.mostrarDatos();
pc2.mostrarDatos();
pc3.mostrarDatos();
pc4.mostrarDatos();


// DESTRUCCIÓN (solo referencias)
pc1 = null;
pc2 = null;
pc3 = null;
pc4 = null;

console.log("Objetos eliminados ");
