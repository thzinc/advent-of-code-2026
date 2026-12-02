package cmd

import (
	"fmt"
	"log"
	"os"
	"slices"
	"strings"

	"github.com/spf13/cobra"
)

var RootCmd = &cobra.Command{
	Short: "Coded waypoint distance tools",
}

var DistanceCmd = &cobra.Command{
	Use:   "distance",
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

var MaximizeCmd = &cobra.Command{
	Use:   "max",
	Short: "Maximizes the distance traveled through coded waypoints",
	RunE: func(cmd *cobra.Command, args []string) error {
		inputPath := cmd.Flag("input").Value.String()

		inputBytes, err := os.ReadFile(inputPath)
		if err != nil {
			return fmt.Errorf("failed to read input file %s: %w", inputPath, err)
		}

		waypoints := strings.Split(string(inputBytes), "")

		distanceFromR := map[string]int{
			"r": 6,
			"o": 1,
			"y": 2,
			"g": 3,
			"b": 4,
			"v": 5,
		}

		tuples := []Tuple{}
		for _, waypoint := range waypoints {
			distance := distanceFromR[waypoint]
			tuples = append(tuples, Tuple{
				Waypoint:      waypoint,
				DistanceFromR: distance,
			})
		}

		slices.SortFunc(tuples, func(a, b Tuple) int { return b.DistanceFromR - a.DistanceFromR })

		maximized := strings.Builder{}
		for _, tuple := range tuples {
			maximized.WriteString(tuple.Waypoint)
		}

		log.Printf("Maximized waypoint list: %s", maximized.String())

		return nil
	},
}

type Tuple struct {
	Waypoint      string
	DistanceFromR int
}

func init() {
	RootCmd.PersistentFlags().StringP("input", "i", "", "path to input file")
	RootCmd.MarkPersistentFlagRequired("input")

	RootCmd.AddCommand(DistanceCmd)
	RootCmd.AddCommand(MaximizeCmd)
}
