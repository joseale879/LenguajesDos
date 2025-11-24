using System;

// CLASE ABSTRACTA
abstract class Dispositivo
{
    public abstract void Encender();   // método abstracto
}

// INTERFAZ
interface IConectable
{
    void ConectarInternet();
}

// CLASE NORMAL
class Computador : Dispositivo, IConectable
{
    public string marca;
    public int ram;

    // --- CONSTRUCTORES ---

    // Constructor NORMAL
    public Computador(string marca)
    {
        this.marca = marca;
    }

    // Constructor SIN PARÁMETROS
    public Computador()
    {
    }

    // Constructor SOBRECARGADO
    public Computador(string marca, int ram)
    {
        this.marca = marca;
        this.ram = ram;
    }

    // Constructor COPIA
    public Computador(Computador otro)
    {
        this.marca = otro.marca;
        this.ram = otro.ram;
    }

    // --- IMPLEMENTACIÓN ---


    public void MostrarDatos()
    {
        Console.WriteLine($"Marca: {marca}, RAM: {ram}GB");
    }
}

// MAIN
class Program
{
    static void Main(string[] args)
    {
        // --- CICLO DE VIDA ---

        // CREACIÓN + INICIALIZACIÓN
        Computador pc1 = new Computador("Dell");        // constructor normal
        Computador pc2 = new Computador("HP", 16);      // constructor sobrecargado
        Computador pc3 = new Computador(pc1);           // constructor copia
        Computador pc4 = new Computador();              // constructor sin parámetros

        // USO
        Console.WriteLine("mostrar");
        pc1.MostrarDatos();
        pc2.MostrarDatos();
        pc3.MostrarDatos();
        pc4.MostrarDatos();

        // "DESTRUCCIÓN"
        pc1 = null;
        pc2 = null;
        pc3 = null;
        pc4 = null;

        GC.Collect(); // opcional
    }
}
