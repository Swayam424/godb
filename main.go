package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"godb/engine"
	"godb/sql"
	"godb/storage"
)

func main() {
	db, err := storage.OpenDatabase("mydb.db", "mydb.wal")
	if err != nil {
		fmt.Println("failed to open database:", err)
		return
	}
	defer db.Close()

	fmt.Println("godb — type SQL statements, or 'exit' to quit")
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("godb> ")
		if !scanner.Scan() {
			break
		}
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if strings.ToLower(line) == "exit" {
			break
		}

		tokens := sql.Tokenize(line)
		stmt, err := sql.NewParser(tokens).Parse()
		if err != nil {
			fmt.Println("parse error:", err)
			continue
		}

		result, err := engine.Execute(db, stmt)
		if err != nil {
			fmt.Println("error:", err)
			continue
		}

		if result != nil {
			rows, ok := result.([]map[string]string)
			if ok {
				for _, row := range rows {
					fmt.Println(row)
				}
				fmt.Printf("(%d rows)\n", len(rows))
			}
		} else {
			fmt.Println("OK")
		}
	}
}
