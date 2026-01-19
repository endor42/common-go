package main

import (
	"fmt"

	"github.com/endor42/common-go/data"
	sql "github.com/endor42/common-go/db/sql"
	"go.uber.org/zap"
)

func main() {
	// Create a development logger for debugging
	logger, _ := zap.NewDevelopment()
	defer logger.Sync()

	fmt.Println("=== Example 1: Query Builder with Logging ===")
	
	// Create a query builder with logger
	q := sql.NewSqlQuery("customers")
	q.Logger = logger // Attach logger to query builder
	q.Flavor = sql.FlavorMysql
	q.Limit = 50
	q.Offset = 0

	// Create filter for active customers with assets > 100000
	filter := data.NewFilter()
	isActiveCriterion, _ := data.NewStringCriterion("is_active", data.CriterionOpEq, "true")
	assetsCriterion, _ := data.NewStringCriterion("assets", data.CriterionOpGt, "100000")
	filter.Criteria = []data.Criterion{isActiveCriterion, assetsCriterion}
	q.Filters = []*data.Filter{filter}

	// Build the SQL - this will log debug information
	sqlQuery := q.GetSql()
	
	fmt.Printf("\nGenerated SQL: %s\n", sqlQuery)
	fmt.Printf("Parameters: %+v\n\n", q.Parameters)

	fmt.Println("=== Example 2: Filter Builder with Logging ===")
	
	// Create filters with complex logic
	filter2 := data.NewFilter()
	cityCriterion, _ := data.NewStringCriterion("city", data.CriterionOpEq, "Rotterdam")
	bioCriterion, _ := data.NewStringCriterion("bio", data.CriterionOpInci, "developer")
	filter2.Criteria = []data.Criterion{cityCriterion, bioCriterion}

	fieldMap := map[string]string{
		"city": "cities",
		"bio":  "customers_profiles",
	}

	// Build filter SQL with logging
	clause, err := sql.BuildFilterSql(
		[]*data.Filter{filter2},
		fieldMap,
		"customers",
		sql.FlavorMysql,
		false,
		"",
		logger, // Pass logger to BuildFilterSql
	)

	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("\nGenerated Filter SQL: %s\n", clause.Statement)
	fmt.Printf("Parameters: %+v\n\n", clause.Parameters)

	fmt.Println("=== Example 3: Query Builder without Logging ===")
	
	// Create a query builder without logger (no debug output)
	q2 := sql.NewSqlQuery("orders")
	q2.Flavor = sql.FlavorPostgres
	q2.Limit = 100

	filter3 := data.NewFilter()
	statusCriterion, _ := data.NewStringCriterion("status", data.CriterionOpEq, "completed")
	filter3.Criteria = []data.Criterion{statusCriterion}
	q2.Filters = []*data.Filter{filter3}

	sqlQuery2 := q2.GetSql()
	
	fmt.Printf("Generated SQL (no logging): %s\n", sqlQuery2)
	fmt.Printf("Parameters: %+v\n", q2.Parameters)
}

