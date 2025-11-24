// "CLASE ABSTRACTA"
class SerVivo {
    hacerSonido() {
        throw new Error("se implementado por la subclase");
    }
}

// "INTERFAZ" simulada
const Movible = {
    moverse() {
        throw new Error("La clase debe implementar moverse()");
    }
};

// CLASE NORMAL
class Animal extends SerVivo {

    constructor(especie, edad) {
        super(); // siempre en JS si heredas
        this.especie = especie || null;
        this.edad = edad || 0;
    }

    // Constructor copia (JS no permite múltiples constructores, se simula con un método ESTÁTICO)
    static copia(otro) {
        return new Animal(otro.especie, otro.edad);
    }

    // Método propio
    mostrarDatos() {
        console.log(`Especie: ${this.especie}, Edad: ${this.edad}`);
    }

}


// MAIN (equivalente)
console.log("uso");

// CREACIÓN + INICIALIZACIÓN
let a1 = new Animal("Perro");          // constructor normal
let a2 = new Animal("Gato", 3);        // constructor "sobrecargado"
let a3 = Animal.copia(a1);             // constructor copia simulado
let a4 = new Animal();                 // sin parámetros

// USO
console.log("mostrar");
a1.mostrarDatos();
a2.mostrarDatos();
a3.mostrarDatos();
a4.mostrarDatos();

// "DESTRUCCIÓN" (en JS solo liberamos referencia)
a1 = null;
a2 = null;
a3 = null;
a4 = null;

console.log("Objetos eliminados");
