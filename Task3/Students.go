package Task3

import (
	"errors"
	"fmt"
	"log"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// 假设有一个名为 students 的表，包含字段 id （主键，自增）、 name （学生姓名，字符串类型）、 age （学生年龄，整数类型）、 grade （学生年级，字符串类型）。
// 要求 ：
// 编写SQL语句向 students 表中插入一条新记录，学生姓名为 "张三"，年龄为 20，年级为 "三年级"。
// 编写SQL语句查询 students 表中所有年龄大于 18 岁的学生信息。
// 编写SQL语句将 students 表中姓名为 "张三" 的学生年级更新为 "四年级"。
// 编写SQL语句删除 students 表中年龄小于 15 岁的学生记录。
// Student 模型定义，对应students表
type Student struct {
	ID    uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	Name  string `gorm:"type:varchar(100);not null" json:"name"`
	Age   int    `gorm:"not null" json:"age"`
	Grade string `gorm:"type:varchar(50);not null" json:"grade"`
	// 可以嵌入gorm.Model获得时间戳等字段 [citation:1]
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

var PostgresDb *gorm.DB

// initDB 初始化数据库连接
func InitDB() {
	// 配置数据库连接信息 [citation:4]
	dsn := "host=localhost user=postgres password=qwert dbname=2025Test port=5432 sslmode=disable TimeZone=Asia/Shanghai"
	var err error
	PostgresDb, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// 测试连接
	sqlDB, err := PostgresDb.DB()
	if err != nil {
		log.Fatal(err)
	}

	// 检查数据库连接
	err = sqlDB.Ping()
	if err != nil {
		log.Fatal("Database ping failed:", err)
	}

	fmt.Println("Successfully connected to database!")

	// 自动迁移表结构 [citation:1]
	err = PostgresDb.AutoMigrate(&Student{}, &Account{}, &Transaction{},
		// For BlogSystem
		&User{}, &Post{}, &Comment{}, &Tag{}, &Category{})
	if err != nil {
		log.Fatal("AutoMigrate failed:", err)
	}

	fmt.Println("Database migration completed!")
}

func CreateStudent(name string, age int, grade string) (Student, error) {
	student := Student{
		Name:  name,
		Age:   age,
		Grade: grade,
	}

	result := PostgresDb.Create(&student)
	if result.Error != nil {
		return Student{}, result.Error
	}

	fmt.Printf("Student created successfully with ID: %d\n", student.ID)
	return student, nil
}

func GetStudents(age int) ([]Student, error) {
	var students []Student
	result := PostgresDb.Where("age > ?", age).Find(&students)
	if result.Error != nil {
		return nil, result.Error
	}
	return students, nil
}

func UpdateStudentGrade(name string, grade string) (Student, error) {
	var student Student
	result := PostgresDb.Model(&student).Where("name = ?", name).Update("grade", grade)
	if result.Error != nil {
		return Student{}, result.Error
	}
	return student, nil
}

func HardDeleteStudent(age uint) (int64, error) {
	var student Student
	result := PostgresDb.Unscoped().Where("age < ?", age).Delete(&student)
	if result.Error != nil {
		return 0, result.Error
	}

	if result.RowsAffected == 0 {
		return 0, errors.New("Students not found for age")
	}
	return result.RowsAffected, nil
}
