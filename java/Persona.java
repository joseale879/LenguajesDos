
// CLASE ABSTRACTA
abstract class SerVivo {
    public abstract void saludar();     // método abstracto
}

// INTERFAZ
interface Trabajador {
    void trabajar();
}

// CLASE NORMAL
class Persona extends SerVivo implements Trabajador {

    public String nombre;
    public int edad;

    // --- CONSTRUCTORES ---

    // Constructor NORMAL
    public Persona(String nombre) {
        this.nombre = nombre;
        this.edad = 0;
    }

    // Constructor SIN PARÁMETROS
    public Persona() {
    }

    // Constructor SOBRECARGADO
    public Persona(String nombre, int edad) {
        this.nombre = nombre;
        this.edad = edad;
    }

    // Constructor COPIA
    public Persona(Persona otra) {
        this.nombre = otra.nombre;
        this.edad = otra.edad;
    }

    // --- IMPLEMENTACIÓN ---
    
    // Método propio
    public void mostrarDatos() {
        System.out.println("Nombre: " + nombre + ", Edad: " + edad);
    }
}


public class Main {
    public static void main(String[] args) {

        // --- CICLO DE VIDA ---

        // CREACIÓN + INICIALIZACIÓN
        Persona p1 = new Persona("Carlos");         // constructor normal
        Persona p2 = new Persona("Ana", 25);        // constructor sobrecargado
        Persona p3 = new Persona(p1);               // constructor copia
        Persona p4 = new Persona();                 // constructor sin parámetros

        // USO
        System.out.println("mostrar");
        p1.mostrarDatos();
        p2.mostrarDatos();
        p3.mostrarDatos();
        p4.mostrarDatos();

        // DESTRUCCIÓN (
        p1 = null;
        p2 = null;
        p3 = null;
        p4 = null;
    }
}
