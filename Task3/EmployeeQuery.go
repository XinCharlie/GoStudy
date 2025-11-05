package Task3

import (
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

// 假设你已经使用Sqlx连接到一个数据库，并且有一个 employees 表，包含字段 id 、 name 、 department 、 salary 。
// 要求 ：
// 编写Go代码，使用Sqlx查询 employees 表中所有部门为 "技术部" 的员工信息，并将结果映射到一个自定义的 Employee 结构体切片中。
// 编写Go代码，使用Sqlx查询 employees 表中工资最高的员工信息，并将结果映射到一个 Employee 结构体中
// Employee 结构体，映射到employees表
type Employee struct {
	ID         int       `db:"id" json:"id"`
	Name       string    `db:"name" json:"name"`
	Department string    `db:"department" json:"department"`
	Salary     float64   `db:"salary" json:"salary"`
	CreatedAt  time.Time `db:"created_at" json:"created_at"` // 假设表中有时间戳字段
}

var SqlxDb *sqlx.DB

// initDB 初始化数据库连接
func InitSqlxDB() error {
	psqlInfo := "host=localhost user=postgres password=qwert dbname=2025Test port=5432 sslmode=disable TimeZone=Asia/Shanghai"

	var err error
	SqlxDb, err = sqlx.Connect("postgres", psqlInfo)
	if err != nil {
		return fmt.Errorf("连接数据库失败: %w", err)
	}

	// 测试连接
	err = SqlxDb.Ping()
	if err != nil {
		return fmt.Errorf("数据库连接测试失败: %w", err)
	}

	// 设置连接池配置
	SqlxDb.SetMaxOpenConns(25)
	SqlxDb.SetMaxIdleConns(25)
	SqlxDb.SetConnMaxLifetime(5 * time.Minute)

	fmt.Println("成功连接到数据库!")
	return nil
}

func CreateSampleData() error {
	// 清空表
	_, err := SqlxDb.Exec("DELETE FROM employees")
	if err != nil {
		return fmt.Errorf("清空表失败: %w", err)
	}

	// 重置序列（如果需要）
	_, err = SqlxDb.Exec("ALTER SEQUENCE employees_id_seq RESTART WITH 1")
	if err != nil {
		return fmt.Errorf("重置序列失败: %w", err)
	}

	// 插入测试数据
	employees := []Employee{
		{Name: "张三", Department: "技术部", Salary: 25000.00},
		{Name: "李四", Department: "技术部", Salary: 28000.00},
		{Name: "王五", Department: "技术部", Salary: 20000.00},
		{Name: "赵六", Department: "销售部", Salary: 22000.00},
		{Name: "钱七", Department: "销售部", Salary: 35000.00},
		{Name: "孙八", Department: "人事部", Salary: 8000.00},
		{Name: "周九", Department: "技术部", Salary: 26000.00},
	}

	for _, emp := range employees {
		query := `INSERT INTO employees (name, department, salary)
		          VALUES ($1, $2, $3)`
		_, err := SqlxDb.Exec(query, emp.Name, emp.Department, emp.Salary)
		if err != nil {
			return fmt.Errorf("插入测试数据失败: %w", err)
		}
	}

	fmt.Printf("成功创建 %d 条测试数据\n", len(employees))
	return nil
}

// GetTechDepartmentEmployees 查询所有部门为"技术部"的员工
func GetTechDepartmentEmployees() ([]Employee, error) {
	var employees []Employee
	query := `SELECT id, name, department, salary, created_at
	          FROM employees
	          WHERE department = $1
	          ORDER BY id`

	err := SqlxDb.Select(&employees, query, "技术部")
	if err != nil {
		return nil, fmt.Errorf("查询技术部员工失败: %w", err)
	}
	return employees, nil
}

// GetHighestPaidEmployee 查询工资最高的员工
func GetHighestPaidEmployee() (*Employee, error) {
	var employee Employee
	query := `SELECT id, name, department, salary, created_at
	          FROM employees
	          ORDER BY salary DESC
	          LIMIT 1`

	err := SqlxDb.Get(&employee, query)
	if err != nil {
		return nil, fmt.Errorf("查询最高工资员工失败: %w", err)
	}
	return &employee, nil
}
