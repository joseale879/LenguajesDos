using System;

// CLASE ABSTRACTA
abstract class Vehiculo
{
    public abstract void Encender();   // método abstracto
}

// INTERFAZ
interface IConducible
{
    void Conducir();
}

// CLASE NORMAL
class Carro : Vehiculo, IConducible
{
    public string marca;
    public string modelo;

    // --- CONSTRUCTORES ---

    // Constructor NORMAL
    public Carro(string marca)
    {
        this.marca = marca;
    }

    // Constructor SIN PARÁMETROS
    public Carro()
    {
    }

    // Constructor SOBRECARGADO
    public Carro(string marca, string modelo)
    {
        this.marca = marca;
        this.modelo = modelo;
    }

    // Constructor COPIA
    public Carro(Carro otro)
    {
        this.marca = otro.marca;
        this.modelo = otro.modelo;
    }

    // --- IMPLEMENTACIÓN ---
    public void MostrarDatos()
    {
        Console.WriteLine($"Marca: {marca}, Modelo: {modelo}");
    }
}

// MAIN
class Program
{
    static void Main(string[] args)
    {
        // --- CICLO DE VIDA ---

        // CREACIÓN + INICIALIZACIÓN
        Carro c1 = new Carro("Mazda");                // constructor normal
        Carro c2 = new Carro("Toyota", "Corolla");    // constructor sobrecargado
        Carro c3 = new Carro(c1);                     // constructor copia
        Carro c4 = new Carro();                       // constructor sin parámetros

        // USO
        Console.WriteLine("mostrar");
        c1.MostrarDatos();
        c2.MostrarDatos();
        c3.MostrarDatos();
        c4.MostrarDatos();

        // "DESTRUCCIÓN"
        c1 = null;
        c2 = null;
        c3 = null;
        c4 = null;

        GC.Collect();   // opcional
    }
}
