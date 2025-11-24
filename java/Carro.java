
// CLASE ABSTRACTA

abstract class Vehiculo {
    public abstract void encender();   // método abstracto
}


// INTERFAZ

interface Conducible {
    void conducir();
}


// CLASE NORMAL

class Carro extends Vehiculo implements Conducible {

    public String marca;
    public String modelo;

    // --- CONSTRUCTORES ---

    // Constructor NORMAL
    public Carro(String marca) {
        this.marca = marca;
    }

    // Constructor SIN PARÁMETROS
    public Carro() {
    }

    // Constructor SOBRECARGADO
    public Carro(String marca, String modelo) {
        this.marca = marca;
        this.modelo = modelo;
    }

    // Constructor COPIA
    public Carro(Carro otro) {
        this.marca = otro.marca;
        this.modelo = otro.modelo;
    }

    // --- IMPLEMENTACIÓN ---

    // Método propio
    public void mostrarDatos() {
        System.out.println("Marca: " + marca + ", Modelo: " + modelo);
    }
}


public class Main {
    public static void main(String[] args) {

        // --- CICLO DE VIDA ---

        // CREACIÓN + INICIALIZACIÓN
        Carro c1 = new Carro("Mazda");           // constructor normal
        Carro c2 = new Carro("Toyota", "Corolla"); // constructor sobrecargado
        Carro c3 = new Carro(c1);               // constructor copia
        Carro c4 = new Carro();                 // constructor sin parámetros

        // USO
        System.out.println("mostrar");
        c1.mostrarDatos();
        c2.mostrarDatos();
        c3.mostrarDatos();
        c4.mostrarDatos();

        // DESTRUCCIÓN 
        c1 = null;
        c2 = null;
        c3 = null;
        c4 = null;
    }
}