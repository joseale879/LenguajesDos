using System;

// CLASE ABSTRACTA
abstract class SerVivo
{
    public abstract void HacerSonido();   // método abstracto
}

// INTERFAZ
interface IMovible
{
    void Moverse();
}

// CLASE NORMAL
class Animal : SerVivo, IMovible
{
    public string especie;
    public int edad;

    // --- CONSTRUCTORES ---

    // Constructor NORMAL
    public Animal(string especie)
    {
        this.especie = especie;
    }

    // Constructor SIN PARÁMETROS
    public Animal()
    {
    }

    // Constructor SOBRECARGADO
    public Animal(string especie, int edad)
    {
        this.especie = especie;
        this.edad = edad;
    }

    // Constructor COPIA
    public Animal(Animal otro)
    {
        this.especie = otro.especie;
        this.edad = otro.edad;
    }



    public void MostrarDatos()
    {
        Console.WriteLine($"Especie: {especie}, Edad: {edad}");
    }
}

// MAIN
class Program
{
    static void Main(string[] args)
    {
        // --- CICLO DE VIDA ---

        // CREACIÓN + INICIALIZACIÓN
        Animal a1 = new Animal("Perro");            // constructor normal
        Animal a2 = new Animal("Gato", 3);          // constructor sobrecargado
        Animal a3 = new Animal(a1);                 // constructor copia
        Animal a4 = new Animal();                   // constructor sin parámetros

        // USO
        Console.WriteLine("mostrar");
        a1.MostrarDatos();
        a2.MostrarDatos();
        a3.MostrarDatos();
        a4.MostrarDatos();

        // "DESTRUCCIÓN"
        a1 = null;
        a2 = null;
        a3 = null;
        a4 = null;

        // Forzar recolección de basura (opcional)
        GC.Collect();
    }
}
