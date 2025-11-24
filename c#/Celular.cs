using System;

// CLASE ABSTRACTA
abstract class DispositivoMovil
{
    public abstract void Encender();   // método abstracto
}

// INTERFAZ
interface IComunicable
{
    void Llamar();
}

// CLASE NORMAL
class Celular : DispositivoMovil, IComunicable
{
    public string marca;
    public string modelo;

    // --- CONSTRUCTORES ---

    // Constructor NORMAL
    public Celular(string marca)
    {
        this.marca = marca;
    }

    // Constructor SIN PARÁMETROS
    public Celular()
    {
    }

    // Constructor SOBRECARGADO
    public Celular(string marca, string modelo)
    {
        this.marca = marca;
        this.modelo = modelo;
    }

    // Constructor COPIA
    public Celular(Celular otro)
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
        Celular cel1 = new Celular("Samsung");           // constructor normal
        Celular cel2 = new Celular("iPhone", "12 Pro");  // constructor sobrecargado
        Celular cel3 = new Celular(cel1);                // constructor copia
        Celular cel4 = new Celular();                    // constructor sin parámetros

        // USO
        Console.WriteLine("celular");
        cel1.MostrarDatos();
        cel2.MostrarDatos();
        cel3.MostrarDatos();
        cel4.MostrarDatos();

        // "DESTRUCCIÓN"
        cel1 = null;
        cel2 = null;
        cel3 = null;
        cel4 = null;

        GC.Collect(); // opcional
    }
}
