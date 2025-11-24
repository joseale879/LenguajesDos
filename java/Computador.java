// CLASE ABSTRACTA
abstract class Dispositivo {
    public abstract void encender();   // método abstracto
}


// INTERFAZ
interface Conectable {
    void conectarInternet();
}


// CLASE NORMAL
class Computador extends Dispositivo implements Conectable {

    public String marca;
    public int ram;

    // --- CONSTRUCTORES ---

    // Constructor NORMAL
    public Computador(String marca) {
        this.marca = marca;
    }

    // Constructor SIN PARÁMETROS
    public Computador() {
    }

    // Constructor SOBRECARGADO
    public Computador(String marca, int ram) {
        this.marca = marca;
        this.ram = ram;
    }

    // Constructor COPIA
    public Computador(Computador otro) {
        this.marca = otro.marca;
        this.ram = otro.ram;
    }

    // --- IMPLEMENTACIÓN ---

    public void mostrarDatos() {
        System.out.println("Marca: " + marca + ", RAM: " + ram + "GB");
    }

}

// MAIN
public class Main {
    public static void main(String[] args) {

        // --- CICLO DE VIDA ---

        // CREACIÓN + INICIALIZACIÓN
        Computador pc1 = new Computador("Dell");         // constructor normal
        Computador pc2 = new Computador("HP", 16);       // constructor sobrecargado
        Computador pc3 = new Computador(pc1);            // constructor copia
        Computador pc4 = new Computador();               // constructor sin parámetros

        // USO
        System.out.println("mostrar");
        pc1.mostrarDatos();
        pc2.mostrarDatos();
        pc3.mostrarDatos();
        pc4.mostrarDatos();


        // DESTRUCCIÓN
        pc1 = null;
        pc2 = null;
        pc3 = null;
        pc4 = null;
    }

}