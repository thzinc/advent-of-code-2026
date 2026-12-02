package cmd

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var RootCmd = &cobra.Command{
	Short: "Counts the distance traveled through a series of coded waypoints",
	RunE: func(cmd *cobra.Command, args []string) error {
		inputPath := cmd.Flag("input").Value.String()

		inputBytes, err := os.ReadFile(inputPath)
		if err != nil {
			return fmt.Errorf("failed to read input file %s: %w", inputPath, err)
		}

		waypoints := strings.Split(string(inputBytes), "")

		indexByWaypoint := map[string]int{
			"r": 0,
			"o": 1,
			"y": 2,
			"g": 3,
			"b": 4,
			"v": 5,
		}

		distance := 0
		lastWaypoint := "r"
		for _, currWaypoint := range waypoints {
			lastIndex := indexByWaypoint[lastWaypoint]
			currIndex := indexByWaypoint[currWaypoint]
			if currIndex <= lastIndex {
				currIndex = currIndex + len(indexByWaypoint)
			}
			movement := currIndex - lastIndex
			distance = distance + movement
			lastWaypoint = currWaypoint
		}

		log.Printf("Distance: %d", distance)

		return nil
	},
}

type Tuple struct {
	PartNumber int
	Count      int
}

func init() {
	RootCmd.Flags().StringP("input", "i", "", "path to input file")
	RootCmd.MarkFlagRequired("input")
}
