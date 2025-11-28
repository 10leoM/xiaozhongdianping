package main

import (
	"fmt"
	"path/filepath"

	"mydianping/backed/config"
	"mydianping/backed/db"

	"github.com/spf13/pflag"
	"gorm.io/gen"
)

func main() {
	configPath := pflag.StringP("config", "c", "../configs/config.yaml", "配置文件路径")
	outputDir := pflag.StringP("out", "o", "../dal", "生成代码的输出目录")
	pflag.Parse()

	config.InitConfig(*configPath)

	mysqlDB, err := db.NewMySQL(config.MysqlOption)
	if err != nil {
		panic(fmt.Errorf("init mysql failed: %w", err))
	}

	// 配置gorm gen的生成选项
	outPath := filepath.ToSlash(filepath.Join(*outputDir, "query"))
	modelPath := filepath.ToSlash(filepath.Join(*outputDir, "model"))

	generator := gen.NewGenerator(gen.Config{
		OutPath:           outPath,
		ModelPkgPath:      modelPath,
		Mode:              gen.WithDefaultQuery | gen.WithoutContext | gen.WithQueryInterface,
		FieldNullable:     false,
		FieldCoverable:    false,
		FieldSignable:     true,
		FieldWithIndexTag: false,
		FieldWithTypeTag:  true,
	})

	generator.UseDB(mysqlDB)

	models := generator.GenerateAllTable()
	generator.ApplyBasic(models...)
	generator.Execute()

	fmt.Printf("generated %d models into %s\n", len(models), filepath.Clean(*outputDir))
}
