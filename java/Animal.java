// CLASE ABSTRACTA
abstract class SerVivo {
    public abstract void hacerSonido();   // método abstracto
}
// INTERFAZ
interface Movible {
    void moverse();
}
// CLASE NORMAL
class Animal extends SerVivo implements Movible {

    public String especie;
    public int edad;

    // --- CONSTRUCTORES ---

    // Constructor NORMAL
    public Animal(String especie) {
        this.especie = especie;
    }

    // Constructor SIN PARÁMETROS
    public Animal() {
    }

    // Constructor SOBRECARGADO
    public Animal(String especie, int edad) {
        this.especie = especie;
        this.edad = edad;
    }

    // Constructor COPIA
    public Animal(Animal otro) {
        this.especie = otro.especie;
        this.edad = otro.edad;
    }

    // --- IMPLEMENTACIÓN ---

    // Método propio
    public void mostrarDatos() {
        System.out.println("Especie: " + especie + ", Edad: " + edad);
    }

}

// MAIN
public class Main {
    public static void main(String[] args) {

        // --- CICLO DE VIDA ---

        // CREACIÓN + INICIALIZACIÓN
        Animal a1 = new Animal("Perro");             // constructor normal
        Animal a2 = new Animal("Gato", 3);           // constructor sobrecargado
        Animal a3 = new Animal(a1);                  // constructor copia
        Animal a4 = new Animal();                    // constructor sin parámetros

        // USO
        System.out.println("mostrar");
        a1.mostrarDatos();
        a2.mostrarDatos();
        a3.mostrarDatos();
        a4.mostrarDatos();

        // DESTRUCCIÓN
        a1 = null;
        a2 = null;
        a3 = null;
        a4 = null;
    }
}

