package controllers

import (
	"go-fiber-test/database"
	m "go-fiber-test/models"
	"regexp"
	"strconv"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

func HelloTest(c *fiber.Ctx) error {
	return c.SendString("Hello, World!")
}

func Fact(c *fiber.Ctx) error {
	result := 1
	n, err := strconv.Atoi(c.Params("number"))
	if err != nil {
		return (err)
	}
	for i := n; i > 0; i-- {
		result *= i
	}
	return c.JSON(result)
}

func NametoAscii(c *fiber.Ctx) error {
	ascii := ""
	s := c.Query("tax_id")
	for _, v := range s {
		ascii += (strconv.Itoa(int(v)) + " ")
	}
	return c.SendString(ascii)
}

func Resgister(c *fiber.Ctx) error {

	user := new(m.User)
	if err := c.BodyParser(&user); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": err.Error(),
		})
	}
	validate := validator.New()

	if err := validate.Struct(user); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(err.Error())
	}

	match, _ := regexp.MatchString(`^[a-zA-z0-9_-]+$`, user.Username)

	if !match {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"field":   "username",
			"message": "Username must be in English, numbers, or symbols (_,-) only.",
		})
	}

	match, _ = regexp.MatchString(`^[a-zA-Z0-9-]{2,30}$`, user.Website)
	if !match {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"field":   "website",
			"message": "The website name must be 2-30 characters long (English, numbers, - ) and should not contain Thai language.",
		})
	}
	return c.JSON(user)

}
func GetDogs(c *fiber.Ctx) error {
	db := database.DBConn
	var dogs []m.Dogs

	db.Find(&dogs) //delelete = null
	return c.Status(200).JSON(dogs)
}

func GetDog(c *fiber.Ctx) error {
	db := database.DBConn
	search := strings.TrimSpace(c.Query("search"))
	var dog []m.Dogs

	result := db.Find(&dog, "dog_id = ?", search)

	// returns found records count, equals `len(users)
	if result.RowsAffected == 0 {
		return c.SendStatus(404)
	}
	return c.Status(200).JSON(&dog)
}

func AddDog(c *fiber.Ctx) error {
	//twst3
	db := database.DBConn
	var dog m.Dogs

	if err := c.BodyParser(&dog); err != nil {
		return c.Status(503).SendString(err.Error())
	}

	db.Create(&dog)
	return c.Status(201).JSON(dog)
}

func UpdateDog(c *fiber.Ctx) error {
	db := database.DBConn
	var dog m.Dogs
	id := c.Params("id")

	if err := c.BodyParser(&dog); err != nil {
		return c.Status(503).SendString(err.Error())
	}

	db.Where("id = ?", id).Updates(&dog)
	return c.Status(200).JSON(dog)
}

func RemoveDog(c *fiber.Ctx) error {
	db := database.DBConn
	id := c.Params("id")
	var dog m.Dogs

	result := db.Delete(&dog, id)

	if result.RowsAffected == 0 {
		return c.SendStatus(404)
	}

	return c.SendStatus(200)
}

func GetDogsJson(c *fiber.Ctx) error {
	db := database.DBConn
	var dogs []m.Dogs
	var countRed, countGreen, countPink, countNoColor int
	db.Find(&dogs)

	var dataResults []m.DogsRes
	for _, v := range dogs {
		typeStr := ""
		if v.DogID > 10 && v.DogID < 50 {
			typeStr = "red"
			countRed++
		} else if v.DogID > 100 && v.DogID < 150 {
			typeStr = "green"
			countGreen++
		} else if v.DogID > 200 && v.DogID < 250 {
			typeStr = "pink"
			countPink++
		} else {
			typeStr = "no color"
			countNoColor++
		}

		d := m.DogsRes{
			Name:  v.Name,  //inet
			DogID: v.DogID, //112
			Type:  typeStr, //no color
		}
		dataResults = append(dataResults, d)
		// sumAmount += v.Amount
	}

	r := m.ResultData{
		Name:         "golang-test",
		Data:         dataResults,
		Count:        len(dogs), //หาผลรวม,
		CountRed:     countRed,
		CountGreen:   countGreen,
		CountPink:    countPink,
		CountNoColor: countNoColor,
	}
	return c.Status(200).JSON(r)
}

func FindDeleteData(c *fiber.Ctx) error {
	db := database.DBConn
	var dogs []m.Dogs

	db.Unscoped().Where("deleted_at IS NOT NULL").Find(&dogs)
	return c.Status(200).JSON(dogs)
}

func GetDogsInRange(c *fiber.Ctx) error {
	db := database.DBConn
	var dogs []m.Dogs
	min := 50
	max := 100
	db.Where("dog_id > ? AND dog_id < ? ", min, max).Find(&dogs) //10ตัว

	return c.Status(200).JSON(dogs)
}
func GetCompanys(c *fiber.Ctx) error {
	db := database.DBConn
	var companys []m.Company

	db.Find(&companys) //delelete = null
	return c.Status(200).JSON(companys)
}

func GetCompany(c *fiber.Ctx) error {
	db := database.DBConn
	search := strings.TrimSpace(c.Query("search"))
	var companys []m.Company

	result := db.Find(&companys, "company_id = ?", search)

	// returns found records count, equals `len(users)
	if result.RowsAffected == 0 {
		return c.SendStatus(404)
	}
	return c.Status(200).JSON(&companys)
}

func AddCompany(c *fiber.Ctx) error {
	//twst3
	db := database.DBConn
	var company m.Company

	if err := c.BodyParser(&company); err != nil {
		return c.Status(503).SendString(err.Error())
	}

	db.Create(&company)
	return c.Status(201).JSON(company)
}

func UpdateCompany(c *fiber.Ctx) error {
	db := database.DBConn
	var company m.Company
	id := c.Params("id")

	if err := c.BodyParser(&company); err != nil {
		return c.Status(503).SendString(err.Error())
	}

	db.Where("id = ?", id).Updates(&company)
	return c.Status(200).JSON(company)
}

func RemoveCompany(c *fiber.Ctx) error {
	db := database.DBConn
	id := c.Params("id")
	var company m.Company

	result := db.Delete(&company, id)

	if result.RowsAffected == 0 {
		return c.SendStatus(404)
	}

	return c.SendStatus(200)
}

func GetProfiles(c *fiber.Ctx) error {
	db := database.DBConn
	var profile []m.Profile

	db.Find(&profile) //delelete = null
	return c.Status(200).JSON(profile)
}

func GetProfile(c *fiber.Ctx) error {
	db := database.DBConn
	search := strings.TrimSpace(c.Query("search"))
	var profile []m.Profile

	result := db.Find(&profile, "company_id = ?", search)

	// returns found records count, equals `len(users)
	if result.RowsAffected == 0 {
		return c.SendStatus(404)
	}
	return c.Status(200).JSON(&profile)
}

func AddProfile(c *fiber.Ctx) error {
	//twst3
	db := database.DBConn
	var Dataprofile []m.Profile

	if err := c.BodyParser(&Dataprofile); err != nil {
		return c.Status(503).SendString(err.Error())
	}
	for _, profile := range Dataprofile {
		db.Create(&profile)
	}

	return c.Status(201).JSON(Dataprofile)
}

func UpdateProfile(c *fiber.Ctx) error {
	db := database.DBConn
	var profile m.Profile
	id := c.Params("id")

	if err := c.BodyParser(&profile); err != nil {
		return c.Status(503).SendString(err.Error())
	}

	db.Where("id = ?", id).Updates(&profile)
	return c.Status(200).JSON(profile)
}

func RemoveProfile(c *fiber.Ctx) error {
	db := database.DBConn
	id := c.Params("id")
	var profile m.Profile

	result := db.Delete(&profile, id)

	if result.RowsAffected == 0 {
		return c.SendStatus(404)
	}

	return c.SendStatus(200)
}

func GetGeneration(c *fiber.Ctx) error {
	db := database.DBConn
	var profile []m.Profile
	var countGenZ, countGenY, countGenX, countBabyBoomer, countGI_Gen int
	db.Find(&profile)

	var dataResults []m.ProfileRes
	for _, v := range profile {
		typeStr := ""
		if v.Age <= 24 {
			typeStr = "GenZ"
			countGenZ++
		} else if v.Age >= 24 && v.Age <= 41 {
			typeStr = "GenY"
			countGenY++
		} else if v.Age >= 42 && v.Age <= 56 {
			typeStr = "GenX"
			countGenX++
		} else if v.Age >= 57 && v.Age <= 75 {
			typeStr = "Baby Boomer"
			countBabyBoomer++
		} else if v.Age >= 75 {
			typeStr = "G.I. Generation"
			countGI_Gen++
		}

		d := m.ProfileRes{
			Name: v.Name,  //inet
			Age:  v.Age,   //112
			Gen:  typeStr, //no color
		}
		dataResults = append(dataResults, d)
		// sumAmount += v.Amount
	}

	r := m.EmployeeGenData{
		Name:          "golang-test",
		Data:          dataResults,
		Count:         len(profile), //หาผลรวม,
		GenZ:          countGenZ,
		GenY:          countGenY,
		GenX:          countGenX,
		Baby_Boomer:   countBabyBoomer,
		GI_Generation: countGI_Gen,
	}
	return c.Status(200).JSON(r)
}

func SearchEmployee(c *fiber.Ctx) error {
	db := database.DBConn
	search := strings.TrimSpace(c.Query("search"))
	var profile []m.Profile

	if search == "" {
		// ไม่มีคำค้นหา
		return c.SendStatus(404)
	}

	result := db.Where("employee_id = ? OR name = ? OR last_name = ?", search, search, search).Find(&profile)

	if result.RowsAffected == 0 {
		return c.SendStatus(404)
	}
	return c.Status(200).JSON(&profile)
}
