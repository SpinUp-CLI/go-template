package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Atom struct {
	Id           string `json:"id"`
	Name         string `json:"name"`
	Symbol       string `json:"symbol"`
	AtomicNumber int    `json:"atomic_number"`
	AtomicMass   string `json:"atomic_mass"`
	Category     string `json:"category"`
}

var atoms = []Atom{
	{Id: "1", Name: "Hydrogen", Symbol: "H", AtomicNumber: 1, AtomicMass: "1.008", Category: "Nonmetal"},
	{Id: "2", Name: "Helium", Symbol: "He", AtomicNumber: 2, AtomicMass: "4.0026", Category: "Noble Gas"},
	{Id: "3", Name: "Lithium", Symbol: "Li", AtomicNumber: 3, AtomicMass: "6.94", Category: "Alkali Metal"},
	{Id: "6", Name: "Carbon", Symbol: "C", AtomicNumber: 6, AtomicMass: "12.011", Category: "Nonmetal"},
	{Id: "7", Name: "Nitrogen", Symbol: "N", AtomicNumber: 7, AtomicMass: "14.007", Category: "Nonmetal"},
	{Id: "8", Name: "Oxygen", Symbol: "O", AtomicNumber: 8, AtomicMass: "16.00", Category: "Nonmetal"},
	{Id: "11", Name: "Sodium", Symbol: "Na", AtomicNumber: 11, AtomicMass: "22.990", Category: "Alkali Metal"},
	{Id: "12", Name: "Magnesium", Symbol: "Mg", AtomicNumber: 12, AtomicMass: "24.305", Category: "Alkaline Earth Metal"},
	{Id: "13", Name: "Aluminum", Symbol: "Al", AtomicNumber: 13, AtomicMass: "26.982", Category: "Post-Transition Metal"},
	{Id: "14", Name: "Silicon", Symbol: "Si", AtomicNumber: 14, AtomicMass: "28.085", Category: "Metalloid"},
	{Id: "16", Name: "Sulfur", Symbol: "S", AtomicNumber: 16, AtomicMass: "32.06", Category: "Nonmetal"},
	{Id: "17", Name: "Chlorine", Symbol: "Cl", AtomicNumber: 17, AtomicMass: "35.45", Category: "Halogen"},
	{Id: "19", Name: "Potassium", Symbol: "K", AtomicNumber: 19, AtomicMass: "39.098", Category: "Alkali Metal"},
	{Id: "20", Name: "Calcium", Symbol: "Ca", AtomicNumber: 20, AtomicMass: "40.078", Category: "Alkaline Earth Metal"},
	{Id: "26", Name: "Iron", Symbol: "Fe", AtomicNumber: 26, AtomicMass: "55.845", Category: "Transition Metal"},
	{Id: "29", Name: "Copper", Symbol: "Cu", AtomicNumber: 29, AtomicMass: "63.546", Category: "Transition Metal"},
	{Id: "30", Name: "Zinc", Symbol: "Zn", AtomicNumber: 30, AtomicMass: "65.38", Category: "Transition Metal"},
	{Id: "47", Name: "Silver", Symbol: "Ag", AtomicNumber: 47, AtomicMass: "107.87", Category: "Transition Metal"},
	{Id: "53", Name: "Iodine", Symbol: "I", AtomicNumber: 53, AtomicMass: "126.90", Category: "Halogen"},
	{Id: "79", Name: "Gold", Symbol: "Au", AtomicNumber: 79, AtomicMass: "196.97", Category: "Transition Metal"},
}

func getAtoms(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, atoms)
}

func postAtoms(c *gin.Context) {
	var newAtom Atom

	err := c.BindJSON(&newAtom)
	if err != nil {
		return
	}

	atoms = append(atoms, newAtom)
	c.IndentedJSON(http.StatusCreated, newAtom)
}

func getAtomByID(c *gin.Context) {
	id := c.Param("id")

	for _, a := range atoms {
		if a.Id == id {
			c.IndentedJSON(http.StatusOK, a)
			return
		}
	}

	c.IndentedJSON(http.StatusNotFound, gin.H{"message": "atom not found"})
}

func main() {
	router := gin.Default()
	router.GET("/atoms", getAtoms)
	router.GET("/atoms/:id", getAtomByID)
	router.POST("/atoms", postAtoms)

	router.Run("localhost:8080")
}
