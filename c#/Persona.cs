using System;

// CLASE ABSTRACTA
abstract class SerVivo
{
    public abstract void Saludar();     // método abstracto
}

// INTERFAZ
interface ITrabajador
{
    void Trabajar();
}

// CLASE NORMAL
class Persona : SerVivo, ITrabajador
{
    public string nombre;
    public int edad;

    // --- CONSTRUCTORES ---

    // Constructor NORMAL
    public Persona(string nombre)
    {
        this.nombre = nombre;
        this.edad = 0;
    }

    // Constructor SIN PARÁMETROS
    public Persona()
    {
    }

    // Constructor SOBRECARGADO
    public Persona(string nombre, int edad)
    {
        this.nombre = nombre;
        this.edad = edad;
    }

    // Constructor COPIA
    public Persona(Persona otra)
    {
        this.nombre = otra.nombre;
        this.edad = otra.edad;
    }

    // --- IMPLEMENTACIÓN ---



    public void MostrarDatos()
    {
        Console.WriteLine($"Nombre: {nombre}, Edad: {edad}");
    }
}

// MAIN
class Program
{
    static void Main(string[] args)
    {
        // --- CICLO DE VIDA ---

        // CREACIÓN + INICIALIZACIÓN
        Persona p1 = new Persona("Carlos");      // constructor normal
        Persona p2 = new Persona("Ana", 25);     // constructor sobrecargado
        Persona p3 = new Persona(p1);            // constructor copia
        Persona p4 = new Persona();              // constructor sin parámetros

        // USO
        Console.WriteLine("mostrar");
        p1.MostrarDatos();
        p2.MostrarDatos();
        p3.MostrarDatos();
        p4.MostrarDatos();

        // "DESTRUCCIÓN"
        p1 = null;
        p2 = null;
        p3 = null;
        p4 = null;

        GC.Collect(); // opcional
    }
}
