// CLASE ABSTRACTA
abstract class DispositivoMovil {
    public abstract void encender();   // método abstracto
}


// INTERFAZ
interface Comunicable {
    void llamar();
}


// CLASE NORMAL
class Celular extends DispositivoMovil implements Comunicable {

    public String marca;
    public String modelo;

    // --- CONSTRUCTORES ---

    // Constructor NORMAL
    public Celular(String marca) {
        this.marca = marca;
    }

    // Constructor SIN PARÁMETROS
    public Celular() {
    }

    // Constructor SOBRECARGADO
    public Celular(String marca, String modelo) {
        this.marca = marca;
        this.modelo = modelo;
    }

    // Constructor COPIA
    public Celular(Celular otro) {
        this.marca = otro.marca;
        this.modelo = otro.modelo;
    }

    // --- IMPLEMENTACIÓN ---

    public void mostrarDatos() {
        System.out.println("Marca: " + marca + ", Modelo: " + modelo);
    }



// MAIN
public class Main {
    public static void main(String[] args) {

        // --- CICLO DE VIDA ---

        // CREACIÓN + INICIALIZACIÓN
        Celular cel1 = new Celular("Samsung");             // constructor normal
        Celular cel2 = new Celular("iPhone", "12 Pro");    // constructor sobrecargado
        Celular cel3 = new Celular(cel1);                  // constructor copia
        Celular cel4 = new Celular();                      // constructor sin parámetros

        // USO
        System.out.println("celular");
        cel1.mostrarDatos();
        cel2.mostrarDatos();
        cel3.mostrarDatos();
        cel4.mostrarDatos();



        // DESTRUCCIÓN
        cel1 = null;
        cel2 = null;
        cel3 = null;
        cel4 = null;
    }
}
