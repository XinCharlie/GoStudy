package Task3

import (
	"fmt"
	"log"
	"time"

	"gorm.io/gorm"
)

// 题目1：模型定义
// 假设你要开发一个博客系统，有以下几个实体： User （用户）、 Post （文章）、 Comment （评论）。
// 要求 ：
// 使用Gorm定义 User 、 Post 和 Comment 模型，其中 User 与 Post 是一对多关系（一个用户可以发布多篇文章）， Post 与 Comment 也是一对多关系（一篇文章可以有多个评论）。
// 编写Go代码，使用Gorm创建这些模型对应的数据库表。

// User 用户模型
type User struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Username  string    `gorm:"type:varchar(50);uniqueIndex;not null" json:"username"`
	Email     string    `gorm:"type:varchar(100);uniqueIndex;not null" json:"email"`
	Password  string    `gorm:"type:varchar(255);not null" json:"-"` // 不序列化密码到JSON
	FirstName string    `gorm:"type:varchar(50)" json:"first_name"`
	LastName  string    `gorm:"type:varchar(50)" json:"last_name"`
	Bio       string    `gorm:"type:text" json:"bio"`                        // 个人简介
	Avatar    string    `gorm:"type:varchar(255)" json:"avatar"`             // 头像URL
	Role      string    `gorm:"type:varchar(20);default:'user'" json:"role"` // 角色: user, admin, moderator
	IsActive  bool      `gorm:"default:true" json:"is_active"`               // 是否激活
	LastLogin time.Time `json:"last_login"`                                  // 最后登录时间

	// 一对多关系: 一个用户可以有多篇文章
	Posts []Post `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"posts,omitempty"`

	// 一对多关系: 一个用户可以有多条评论
	Comments     []Comment `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"comments,omitempty"`
	PostCount    int       `gorm:"default:0" json:"post_count"`    // 用户文章数量统计
	CommentCount int       `gorm:"default:0" json:"comment_count"` // 用户评论数量统计
	LastActive   time.Time `json:"last_active"`                    // 最后活动时间
	// 时间戳
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName 指定表名
func (User) TableName() string {
	return "blog_users"
}

// Post 文章模型
type Post struct {
	ID            uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Title         string    `gorm:"type:varchar(255);not null;index" json:"title"`
	Slug          string    `gorm:"type:varchar(255);uniqueIndex;not null" json:"slug"`                 // URL友好的标题
	Content       string    `gorm:"type:text;not null" json:"content"`                                  // 文章内容
	Summary       string    `gorm:"type:text" json:"summary"`                                           // 文章摘要
	FeaturedImage string    `gorm:"type:varchar(255)" json:"featured_image"`                            // 特色图片
	Status        string    `gorm:"type:varchar(20);default:'draft';index" json:"status"`               // 状态: draft, published, archived
	IsPublished   bool      `gorm:"default:false;index" json:"is_published"`                            // 是否发布
	PublishedAt   time.Time `json:"published_at"`                                                       // 发布时间
	ViewCount     int       `gorm:"default:0" json:"view_count"`                                        // 阅读次数
	LikeCount     int       `gorm:"default:0" json:"like_count"`                                        // 点赞数
	CommentCount  int       `gorm:"default:0" json:"comment_count"`                                     // 文章评论数量
	CommentStatus string    `gorm:"type:varchar(20);default:'no_comments';index" json:"comment_status"` // 评论状态: no_comments, has_comments, hot_discussion
	// 外键: 属于哪个用户
	UserID uint `gorm:"not null;index" json:"user_id"`
	//  belongsTo关系: 文章属于用户
	User User `gorm:"foreignKey:UserID" json:"user,omitempty"`

	// 一对多关系: 一篇文章可以有多个评论
	Comments []Comment `gorm:"foreignKey:PostID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"comments,omitempty"`

	// 多对多关系: 文章可以有多个标签
	Tags []Tag `gorm:"many2many:post_tags;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"tags,omitempty"`

	// 多对多关系: 文章可以有多个分类
	Categories []Category `gorm:"many2many:post_categories;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"categories,omitempty"`

	// 时间戳
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName 指定表名
func (Post) TableName() string {
	return "posts"
}

// Comment 评论模型
type Comment struct {
	ID        uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	Content   string `gorm:"type:text;not null" json:"content"`                      // 评论内容
	Status    string `gorm:"type:varchar(20);default:'pending';index" json:"status"` // 状态: pending, approved, rejected
	IPAddress string `gorm:"type:varchar(45)" json:"ip_address"`                     // 评论者IP地址
	UserAgent string `gorm:"type:text" json:"user_agent"`                            // 用户代理

	// 外键: 属于哪篇文章
	PostID uint `gorm:"not null;index" json:"post_id"`
	// belongsTo关系: 评论属于文章
	Post Post `gorm:"foreignKey:PostID" json:"post,omitempty"`

	// 外键: 由哪个用户发布 (可以为空，允许匿名评论)
	UserID *uint `gorm:"index" json:"user_id,omitempty"`
	// belongsTo关系: 评论属于用户 (可选)
	User *User `gorm:"foreignKey:UserID" json:"user,omitempty"`

	// 自引用关系: 评论可以回复其他评论
	ParentID *uint     `gorm:"index" json:"parent_id,omitempty"`
	Replies  []Comment `gorm:"foreignKey:ParentID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"replies,omitempty"`

	// 时间戳
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName 指定表名
func (Comment) TableName() string {
	return "comments"
}

// Tag 标签模型 (用于文章标签)
type Tag struct {
	ID    uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	Name  string `gorm:"type:varchar(50);uniqueIndex;not null" json:"name"`
	Slug  string `gorm:"type:varchar(50);uniqueIndex;not null" json:"slug"`
	Color string `gorm:"type:varchar(7)" json:"color"` // 标签颜色，如 #FF0000

	// 多对多关系: 标签可以属于多篇文章
	Posts []Post `gorm:"many2many:post_tags;" json:"posts,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName 指定表名
func (Tag) TableName() string {
	return "tags"
}

// Category 分类模型 (用于文章分类)
type Category struct {
	ID          uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	Name        string     `gorm:"type:varchar(50);uniqueIndex;not null" json:"name"`
	Slug        string     `gorm:"type:varchar(50);uniqueIndex;not null" json:"slug"`
	Description string     `gorm:"type:text" json:"description"`
	ParentID    *uint      `gorm:"index" json:"parent_id,omitempty"` // 父分类ID，支持多级分类
	Children    []Category `gorm:"foreignKey:ParentID" json:"children,omitempty"`

	// 多对多关系: 分类可以包含多篇文章
	Posts []Post `gorm:"many2many:post_categories;" json:"posts,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName 指定表名
func (Category) TableName() string {
	return "categories"
}

func CreateBlobSampleData(PostgresDb *gorm.DB) error {
	// 创建用户
	blog_users := []User{
		{
			Username:  "admin",
			Email:     "admin@blog.com",
			Password:  "hashed_password_1", // 实际应用中应该使用bcrypt等加密
			FirstName: "张",
			LastName:  "管理员",
			Bio:       "系统管理员",
			Role:      "admin",
			LastLogin: time.Now(),
		},
		{
			Username:  "author1",
			Email:     "author1@blog.com",
			Password:  "hashed_password_2",
			FirstName: "李",
			LastName:  "作者",
			Bio:       "技术博客作者",
			Role:      "user",
			LastLogin: time.Now().Add(-24 * time.Hour),
		},
		{
			Username:  "reader1",
			Email:     "reader1@blog.com",
			Password:  "hashed_password_3",
			FirstName: "王",
			LastName:  "读者",
			Bio:       "热爱阅读的读者",
			Role:      "user",
			LastLogin: time.Now().Add(-48 * time.Hour),
		},
	}

	for i := range blog_users {
		result := PostgresDb.Create(&blog_users[i])
		if result.Error != nil {
			return fmt.Errorf("创建用户失败: %w", result.Error)
		}
	}
	fmt.Printf("创建了 %d 个用户\n", len(blog_users))

	// 创建标签
	tags := []Tag{
		{Name: "Go语言", Slug: "go", Color: "#00ADD8"},
		{Name: "数据库", Slug: "database", Color: "#336791"},
		{Name: "Web开发", Slug: "web-development", Color: "#E44D26"},
		{Name: "算法", Slug: "algorithm", Color: "#F89820"},
	}

	for i := range tags {
		result := PostgresDb.Create(&tags[i])
		if result.Error != nil {
			return fmt.Errorf("创建标签失败: %w", result.Error)
		}
	}
	fmt.Printf("创建了 %d 个标签\n", len(tags))

	// 创建分类
	categories := []Category{
		{Name: "编程语言", Slug: "programming-languages", Description: "各种编程语言教程"},
		{Name: "后端开发", Slug: "backend-development", Description: "服务器端开发技术"},
		{Name: "前端开发", Slug: "frontend-development", Description: "客户端开发技术"},
	}

	for i := range categories {
		result := PostgresDb.Create(&categories[i])
		if result.Error != nil {
			return fmt.Errorf("创建分类失败: %w", result.Error)
		}
	}
	fmt.Printf("创建了 %d 个分类\n", len(categories))

	// 创建文章
	posts := []Post{
		{
			Title:       "Go语言入门指南",
			Slug:        "go-language-tutorial",
			Content:     "这是一篇关于Go语言入门的详细教程...",
			Summary:     "学习Go语言的基础语法和特性",
			Status:      "published",
			IsPublished: true,
			PublishedAt: time.Now(),
			UserID:      blog_users[1].ID, // author1的文章
		},
		{
			Title:       "GORM使用指南",
			Slug:        "gorm-tutorial",
			Content:     "这篇教程将介绍如何使用GORM进行数据库操作...",
			Summary:     "深入学习GORM的高级特性",
			Status:      "published",
			IsPublished: true,
			PublishedAt: time.Now().Add(-24 * time.Hour),
			UserID:      blog_users[1].ID,
		},
		{
			Title:       "数据库设计原则",
			Slug:        "database-design-principles",
			Content:     "良好的数据库设计是应用成功的关键...",
			Summary:     "介绍数据库设计的最佳实践",
			Status:      "draft",
			IsPublished: false,
			UserID:      blog_users[0].ID, // admin的文章
		},
	}

	var err error
	for i := range posts {
		result := PostgresDb.Create(&posts[i])
		if result.Error != nil {
			return fmt.Errorf("创建文章失败: %w", result.Error)
		}

		// 为文章关联标签和分类
		switch i {
		case 0:
			// 第一篇文章关联Go语言标签和编程语言分类
			err = PostgresDb.Model(&posts[i]).Association("Tags").Append(&tags[0])
			if err != nil {
				return fmt.Errorf("创建文章失败: %w", result.Error)
			}
			err = PostgresDb.Model(&posts[i]).Association("Categories").Append(&categories[0], &categories[1])
			if err != nil {
				return fmt.Errorf("创建文章失败: %w", result.Error)
			}
		case 1:
			// 第二篇文章关联Go语言和数据库标签，后端开发分类
			err = PostgresDb.Model(&posts[i]).Association("Tags").Append(&tags[0], &tags[1])
			if err != nil {
				return fmt.Errorf("创建文章失败: %w", result.Error)
			}
			err = PostgresDb.Model(&posts[i]).Association("Categories").Append(&categories[1])
			if err != nil {
				return fmt.Errorf("创建文章失败: %w", result.Error)
			}
		}
	}
	fmt.Printf("创建了 %d 篇文章\n", len(posts))

	// 创建评论
	comments := []Comment{
		{
			Content:   "这篇教程写得很好，对我帮助很大！",
			Status:    "approved",
			PostID:    posts[0].ID,
			UserID:    &blog_users[2].ID, // reader1的评论
			IPAddress: "192.168.1.100",
		},
		{
			Content:   "期待更多关于Go语言的教程",
			Status:    "approved",
			PostID:    posts[0].ID,
			UserID:    &blog_users[2].ID,
			IPAddress: "192.168.1.100",
		},
		{
			Content:   "匿名用户的评论",
			Status:    "pending",
			PostID:    posts[1].ID,
			UserID:    nil, // 匿名评论
			IPAddress: "10.0.0.1",
		},
	}

	for i := range comments {
		result := PostgresDb.Create(&comments[i])
		if result.Error != nil {
			return fmt.Errorf("创建评论失败: %w", result.Error)
		}
	}
	fmt.Printf("创建了 %d 条评论\n", len(comments))

	return nil
}

func CreateAdditionalIndexes(PostgresDb *gorm.DB) error {
	// 为posts表创建全文搜索索引
	err := PostgresDb.Exec(`
		CREATE INDEX IF NOT EXISTS idx_posts_title_content
		ON posts USING gin(to_tsvector('english', title || ' ' || content));
	`).Error
	if err != nil {
		return err
	}

	// 为用户名字段创建不区分大小写的索引
	err = PostgresDb.Exec(`
		CREATE INDEX IF NOT EXISTS idx_blog_users_username_ci
		ON blog_users (LOWER(username));
	`).Error
	if err != nil {
		return err
	}

	// 为邮箱字段创建不区分大小写的索引
	err = PostgresDb.Exec(`
		CREATE INDEX IF NOT EXISTS idx_blog_users_email_ci
		ON blog_users (LOWER(email));
	`).Error
	if err != nil {
		return err
	}

	fmt.Println("额外索引创建完成!")
	return nil
}

func GetUserPostsWithComments(db *gorm.DB, userID uint) (User, error) {
	var user User

	// 通过Preload链式加载关联数据
	err := db.
		Preload("Posts", func(db *gorm.DB) *gorm.DB { // 预加载用户的文章
			return db.Order("posts.created_at DESC") // 按文章创建时间倒序排列
		}).
		Preload("Posts.Comments", func(db *gorm.DB) *gorm.DB { // 预加载每篇文章的评论
			return db.Order("comments.created_at ASC") // 按评论创建时间正序排列
		}).
		Preload("Posts.Comments.User", func(db *gorm.DB) *gorm.DB { // 预加载评论的作者信息
			return db.Select("id, username") // 只选择需要的用户字段，避免暴露密码等敏感信息
		}).
		Where("blog_users.id = ?", userID).
		First(&user).Error
	if err != nil {
		return User{}, fmt.Errorf("查询用户文章及评论失败: %w", err)
	}

	return user, nil
}

func (p *Post) BeforeCreate(tx *gorm.DB) error {
	// 如果文章状态是published且发布时间为空，设置发布时间
	if p.IsPublished && p.PublishedAt.IsZero() {
		p.PublishedAt = time.Now()
	}

	// 如果slug为空，根据标题生成slug
	if p.Slug == "" {
		p.Slug = generateSlug(p.Title)
	}

	fmt.Printf("准备创建文章: %s\n", p.Title)
	return nil
}

// AfterCreate Post创建后的钩子 - 更新用户的文章数量统计
func (p *Post) AfterCreate(tx *gorm.DB) error {
	fmt.Printf("文章创建完成: %s (ID: %d), 开始更新用户文章统计\n", p.Title, p.ID)

	// 更新用户的文章数量
	result := tx.Model(&User{}).Where("id = ?", p.UserID).
		Update("post_count", gorm.Expr("post_count + 1"))

	if result.Error != nil {
		return fmt.Errorf("更新用户文章数量失败: %w", result.Error)
	}

	// 更新用户的最后活动时间
	result = tx.Model(&User{}).Where("id = ?", p.UserID).
		Update("last_active", time.Now())

	if result.Error != nil {
		return fmt.Errorf("更新用户最后活动时间失败: %w", result.Error)
	}

	fmt.Printf("用户 %d 的文章数量已更新\n", p.UserID)
	return nil
}

// BeforeUpdate Post更新前的钩子 - 检查状态变化
func (p *Post) BeforeUpdate(tx *gorm.DB) error {
	// 如果文章从草稿变为发布状态，设置发布时间
	if p.IsPublished {
		var oldPost Post
		if err := tx.First(&oldPost, p.ID).Error; err == nil {
			if !oldPost.IsPublished && p.PublishedAt.IsZero() {
				p.PublishedAt = time.Now()
				fmt.Printf("文章 %s 已发布，设置发布时间: %s\n", p.Title, p.PublishedAt.Format("2006-01-02 15:04:05"))
			}
		}
	}
	return nil
}

// AfterUpdate Post更新后的钩子 - 同步缓存或索引
func (p *Post) AfterUpdate(tx *gorm.DB) error {
	fmt.Printf("文章已更新: %s (ID: %d)\n", p.Title, p.ID)
	// 这里可以添加更新搜索引擎索引、清除缓存等操作
	return nil
}

// BeforeDelete Post删除前的钩子 - 备份或记录日志
func (p *Post) BeforeDelete(tx *gorm.DB) error {
	fmt.Printf("准备删除文章: %s (ID: %d)\n", p.Title, p.ID)

	// 在实际应用中，这里可以添加备份逻辑
	// 或者记录删除日志用于审计

	return nil
}

// AfterDelete Post删除后的钩子 - 更新用户的文章数量统计
func (p *Post) AfterDelete(tx *gorm.DB) error {
	fmt.Printf("文章删除完成: %s (ID: %d), 开始更新用户文章统计\n", p.Title, p.ID)

	// 更新用户的文章数量（减少）
	result := tx.Model(&User{}).Where("id = ?", p.UserID).
		Update("post_count", gorm.Expr("GREATEST(0, post_count - 1)"))

	if result.Error != nil {
		return fmt.Errorf("更新用户文章数量失败: %w", result.Error)
	}

	fmt.Printf("用户 %d 的文章数量已减少\n", p.UserID)
	return nil
}

// ==============================
// Comment 模型的钩子函数
// ==============================

// BeforeCreate Comment创建前的钩子 - 验证和预处理
func (c *Comment) BeforeCreate(tx *gorm.DB) error {
	// 检查评论内容长度
	if len(c.Content) < 2 {
		return fmt.Errorf("评论内容太短，至少需要2个字符")
	}

	if len(c.Content) > 1000 {
		return fmt.Errorf("评论内容太长，最多允许1000个字符")
	}

	// 设置默认状态
	if c.Status == "" {
		c.Status = "pending"
	}

	fmt.Printf("准备创建评论，目标文章ID: %d\n", c.PostID)
	return nil
}

// AfterCreate Comment创建后的钩子 - 更新文章评论统计
func (c *Comment) AfterCreate(tx *gorm.DB) error {
	fmt.Printf("评论创建完成 (ID: %d), 开始更新文章评论统计\n", c.ID)

	// 更新文章的评论数量
	result := tx.Model(&Post{}).Where("id = ?", c.PostID).
		Update("comment_count", gorm.Expr("comment_count + 1"))

	if result.Error != nil {
		return fmt.Errorf("更新文章评论数量失败: %w", result.Error)
	}

	// 更新文章的评论状态
	result = tx.Model(&Post{}).Where("id = ?", c.PostID).
		Update("comment_status", "has_comments")

	if result.Error != nil {
		return fmt.Errorf("更新文章评论状态失败: %w", result.Error)
	}

	// 如果评论有用户，更新用户的评论数量
	if c.UserID != nil {
		result = tx.Model(&User{}).Where("id = ?", *c.UserID).
			Update("comment_count", gorm.Expr("comment_count + 1"))

		if result.Error != nil {
			return fmt.Errorf("更新用户评论数量失败: %w", result.Error)
		}

		// 更新用户的最后活动时间
		result = tx.Model(&User{}).Where("id = ?", *c.UserID).
			Update("last_active", time.Now())

		if result.Error != nil {
			return fmt.Errorf("更新用户最后活动时间失败: %w", result.Error)
		}
	}

	fmt.Printf("文章 %d 的评论统计已更新\n", c.PostID)
	return nil
}

// BeforeDelete Comment删除前的钩子 - 检查权限和依赖关系
func (c *Comment) BeforeDelete(tx *gorm.DB) error {
	fmt.Printf("准备删除评论 (ID: %d)\n", c.ID)

	// 检查是否有子评论
	var childCount int64
	tx.Model(&Comment{}).Where("parent_id = ?", c.ID).Count(&childCount)
	if childCount > 0 {
		fmt.Printf("警告: 评论 %d 有 %d 条回复，删除操作将同时删除所有回复\n", c.ID, childCount)
	}

	return nil
}

// AfterDelete Comment删除后的钩子 - 更新文章评论状态
func (c *Comment) AfterDelete(tx *gorm.DB) error {
	fmt.Printf("评论删除完成 (ID: %d), 开始更新文章评论状态\n", c.ID)

	// 获取文章当前的评论数量
	var post Post
	if err := tx.First(&post, c.PostID).Error; err != nil {
		return fmt.Errorf("查询文章失败: %w", err)
	}

	// 更新文章的评论数量
	result := tx.Model(&Post{}).Where("id = ?", c.PostID).
		Update("comment_count", gorm.Expr("GREATEST(0, comment_count - 1)"))

	if result.Error != nil {
		return fmt.Errorf("更新文章评论数量失败: %w", result.Error)
	}

	// 检查评论数量，如果为0则更新评论状态
	var remainingComments int64
	tx.Model(&Comment{}).Where("post_id = ?", c.PostID).Count(&remainingComments)

	if remainingComments == 0 {
		result = tx.Model(&Post{}).Where("id = ?", c.PostID).
			Update("comment_status", "no_comments")

		if result.Error != nil {
			return fmt.Errorf("更新文章评论状态失败: %w", result.Error)
		}

		fmt.Printf("文章 %d 已无评论，评论状态更新为 'no_comments'\n", c.PostID)
	} else {
		fmt.Printf("文章 %d 还有 %d 条评论\n", c.PostID, remainingComments)
	}

	// 如果评论有用户，更新用户的评论数量
	if c.UserID != nil {
		result = tx.Model(&User{}).Where("id = ?", *c.UserID).
			Update("comment_count", gorm.Expr("GREATEST(0, comment_count - 1)"))

		if result.Error != nil {
			return fmt.Errorf("更新用户评论数量失败: %w", result.Error)
		}
	}

	return nil
}

// ==============================
// 辅助函数
// ==============================

// generateSlug 根据标题生成URL友好的slug
func generateSlug(title string) string {
	// 简单的slug生成逻辑，实际应用中可能需要更复杂的处理
	// 包括去除特殊字符、处理多语言等
	slug := ""
	for _, char := range title {
		if (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') || (char >= '0' && char <= '9') {
			slug += string(char)
		} else if char == ' ' {
			slug += "-"
		}
	}
	if slug == "" {
		slug = fmt.Sprintf("post-%d", time.Now().Unix())
	}
	return slug
}

// demonstrateHooks 演示钩子函数的效果
func DemonstrateHooks(PostgresDb *gorm.DB) {
	fmt.Println("\n=== 演示钩子函数效果 ===")

	// 查询用户信息，显示文章数量
	var users []User
	PostgresDb.Find(&users)
	fmt.Println("用户文章统计:")
	for _, user := range users {
		fmt.Printf(" - %s: %d 篇文章, %d 条评论\n",
			user.Username, user.PostCount, user.CommentCount)
	}

	// 查询文章信息，显示评论状态
	var posts []Post
	PostgresDb.Preload("User").Find(&posts)
	fmt.Println("\n文章评论状态:")
	for _, post := range posts {
		fmt.Printf(" - 《%s》(作者: %s): %d 条评论, 状态: %s\n",
			post.Title, post.User.Username, post.CommentCount, post.CommentStatus)
	}

	// 演示删除评论并观察状态变化
	fmt.Println("\n=== 演示删除评论的钩子函数 ===")
	var comment Comment
	PostgresDb.First(&comment)

	fmt.Printf("准备删除评论: %s\n", comment.Content)
	result := PostgresDb.Delete(&comment)
	if result.Error != nil {
		log.Printf("删除评论失败: %v", result.Error)
		return
	}

	// 重新查询文章状态
	var updatedPost Post
	PostgresDb.First(&updatedPost, comment.PostID)
	fmt.Printf("删除评论后，文章评论状态: %s, 评论数量: %d\n",
		updatedPost.CommentStatus, updatedPost.CommentCount)

	// 重新查询用户统计
	var updatedUser User
	if comment.UserID != nil {
		PostgresDb.First(&updatedUser, *comment.UserID)
		fmt.Printf("删除评论后，用户 %s 的评论数量: %d\n",
			updatedUser.Username, updatedUser.CommentCount)
	}
}

// 演示文章创建和删除的钩子函数
func DemonstratePostHooks(PostgresDb *gorm.DB) {
	fmt.Println("\n=== 演示文章钩子函数 ===")

	var user User
	PostgresDb.First(&user)

	// 创建新文章
	newPost := Post{
		Title:       "测试钩子函数的新文章",
		Content:     "这篇文章用于测试创建和删除的钩子函数...",
		Status:      "published",
		IsPublished: true,
		UserID:      user.ID,
	}

	fmt.Printf("准备为用户 %s 创建新文章...\n", user.Username)
	result := PostgresDb.Create(&newPost)
	if result.Error != nil {
		log.Printf("创建文章失败: %v", result.Error)
		return
	}

	// 查询更新后的用户信息
	var updatedUser User
	PostgresDb.First(&updatedUser, user.ID)
	fmt.Printf("创建文章后，用户 %s 的文章数量: %d\n",
		updatedUser.Username, updatedUser.PostCount)

	// 删除文章
	fmt.Printf("准备删除文章: %s\n", newPost.Title)
	result = PostgresDb.Delete(&newPost)
	if result.Error != nil {
		log.Printf("删除文章失败: %v", result.Error)
		return
	}

	// 再次查询用户信息
	PostgresDb.First(&updatedUser, user.ID)
	fmt.Printf("删除文章后，用户 %s 的文章数量: %d\n",
		updatedUser.Username, updatedUser.PostCount)
}
