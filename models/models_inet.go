package models

import "gorm.io/gorm"

type User struct {
	Email    string `json:"email" validate:"required,email,min=3,max=32"`
	Username string `json:"username" validate:"required"`
	Password string `json:"pass" validate:"required,min=6,max=20"`
	LineID   string `json:"lineid"`
	Tel      string `json:"tel" validate:"required,e164"`
	Business string `json:"business_type" validate:"required"`
	Website  string `json:"website" validate:"required"`
}

type Dogs struct {
	gorm.Model
	Name  string `json:"name"`
	DogID int    `json:"dog_id"`
}

type DogsRes struct {
	Name  string `json:"name"`
	DogID int    `json:"dog_id"`
	Type  string `json:"type"`
}

type Company struct {
	gorm.Model
	Name      string `json:"name"`
	Company   int    `json:"company_id"`
	Address   string `json:"address"`
	Employee  int    `json:"emp"`
	Telephone string `json:"tel"`
}
type ResultData struct {
	Count        int       `json:"count"`
	Data         []DogsRes `json:"data"`
	Name         string    `json:"name"`
	CountRed     int       `json:"sum_red"`
	CountGreen   int       `json:"sum_green"`
	CountPink    int       `json:"sum_pink"`
	CountNoColor int       `json:"sum_nocolor"`
}

type Profile struct {
	gorm.Model
	EmployeeID int    `json:"employee_id"`
	Name       string `json:"name"`
	LastName   string `json:"lastname"`
	Birthday   string `json:"birthday"`
	Age        int    `json:"age"`
	Email      string `json:"email"`
	Telephone  string `json:"tel"`
}

type ProfileRes struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
	Gen  string `json:"gen"`
}

type EmployeeGenData struct {
	Count         int          `json:"count"`
	Data          []ProfileRes `json:"data"`
	Name          string       `json:"name"`
	GenZ          int          `json:"sum_z"`
	GenY          int          `json:"sum_y"`
	GenX          int          `json:"sum_x"`
	Baby_Boomer   int          `json:"sum_baby"`
	GI_Generation int          `json:"sum_gi"`
}
