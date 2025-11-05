package Task3

// 假设有一个 books 表，包含字段 id 、 title 、 author 、 price 。
// 要求 ：
// 定义一个 Book 结构体，包含与 books 表对应的字段。
// 编写Go代码，使用Sqlx执行一个复杂的查询，例如查询价格大于 50 元的书籍，并将结果映射到 Book 结构体切片中，确保类型安全。
import (
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq" // PostgreSQL驱动
)

// Book 结构体，映射到books表
type Book struct {
	ID          int       `db:"id" json:"id"`
	Title       string    `db:"title" json:"title"`
	Author      string    `db:"author" json:"author"`
	Price       float64   `db:"price" json:"price"`
	ISBN        string    `db:"isbn" json:"isbn,omitempty"`       // 可选字段
	PublishDate time.Time `db:"publish_date" json:"publish_date"` // 出版日期
	CreatedAt   time.Time `db:"created_at" json:"created_at"`     // 创建时间
	UpdatedAt   time.Time `db:"updated_at" json:"updated_at"`     // 更新时间
	InStock     bool      `db:"in_stock" json:"in_stock"`         // 是否在库
	Category    string    `db:"category" json:"category"`         // 分类
	PageCount   int       `db:"page_count" json:"page_count"`     // 页数
	Rating      float64   `db:"rating" json:"rating"`             // 评分
}

func GetExpensiveBooks(SqlxDb *sqlx.DB, minPrice float64) ([]Book, error) {
	var books []Book

	query := `
		SELECT id, title, author, price, isbn, publish_date,
		       created_at, updated_at, in_stock, category, page_count, rating
		FROM books
		WHERE price > $1
		ORDER BY price DESC, title ASC`

	err := SqlxDb.Select(&books, query, minPrice)
	if err != nil {
		return nil, fmt.Errorf("查询价格大于 %.2f 的书籍失败: %w", minPrice, err)
	}

	fmt.Printf("找到 %d 本价格大于 %.2f 的书籍\n", len(books), minPrice)
	return books, nil
}

func CreateSampleBooks(SqlxDb *sqlx.DB) error {
	// 清空表
	_, err := SqlxDb.Exec("DELETE FROM books")
	if err != nil {
		return fmt.Errorf("清空表失败: %w", err)
	}

	// 重置序列
	_, err = SqlxDb.Exec("ALTER SEQUENCE books_id_seq RESTART WITH 1")
	if err != nil {
		return fmt.Errorf("重置序列失败: %w", err)
	}

	// 插入测试数据
	books := []Book{
		{
			Title:       "Go语言高级编程",
			Author:      "张三",
			Price:       75.50,
			ISBN:        "978-7-121-12345-6",
			PublishDate: time.Date(2022, 5, 10, 0, 0, 0, 0, time.UTC),
			Category:    "编程",
			PageCount:   350,
			Rating:      4.5,
			InStock:     true,
		},
		{
			Title:       "深入理解计算机系统",
			Author:      "李四",
			Price:       89.00,
			ISBN:        "978-7-121-12346-7",
			PublishDate: time.Date(2021, 3, 15, 0, 0, 0, 0, time.UTC),
			Category:    "计算机科学",
			PageCount:   520,
			Rating:      4.8,
			InStock:     true,
		},
		{
			Title:       "算法导论",
			Author:      "王五",
			Price:       128.00,
			ISBN:        "978-7-121-12347-8",
			PublishDate: time.Date(2020, 8, 20, 0, 0, 0, 0, time.UTC),
			Category:    "算法",
			PageCount:   780,
			Rating:      4.9,
			InStock:     false,
		},
		{
			Title:       "Go语言实战",
			Author:      "张三",
			Price:       45.00,
			ISBN:        "978-7-121-12348-9",
			PublishDate: time.Date(2023, 1, 5, 0, 0, 0, 0, time.UTC),
			Category:    "编程",
			PageCount:   280,
			Rating:      4.2,
			InStock:     true,
		},
		{
			Title:       "数据库系统概念",
			Author:      "赵六",
			Price:       95.00,
			ISBN:        "978-7-121-12349-0",
			PublishDate: time.Date(2019, 11, 30, 0, 0, 0, 0, time.UTC),
			Category:    "数据库",
			PageCount:   650,
			Rating:      4.6,
			InStock:     true,
		},
		{
			Title:       "Python编程入门",
			Author:      "钱七",
			Price:       35.00,
			ISBN:        "978-7-121-12350-1",
			PublishDate: time.Date(2023, 6, 12, 0, 0, 0, 0, time.UTC),
			Category:    "编程",
			PageCount:   320,
			Rating:      4.0,
			InStock:     true,
		},
		{
			Title:       "机器学习实战",
			Author:      "孙八",
			Price:       110.00,
			ISBN:        "978-7-121-12351-2",
			PublishDate: time.Date(2022, 9, 8, 0, 0, 0, 0, time.UTC),
			Category:    "人工智能",
			PageCount:   480,
			Rating:      4.7,
			InStock:     true,
		},
	}

	for _, book := range books {
		query := `
			INSERT INTO books (title, author, price, isbn, publish_date, category, page_count, rating, in_stock)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`

		_, err := SqlxDb.Exec(query,
			book.Title, book.Author, book.Price, book.ISBN, book.PublishDate,
			book.Category, book.PageCount, book.Rating, book.InStock)
		if err != nil {
			return fmt.Errorf("插入测试数据失败: %w", err)
		}
	}

	fmt.Printf("成功创建 %d 条测试数据\n", len(books))
	return nil
}
