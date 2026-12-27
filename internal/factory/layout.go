package factory

import "github.com/tovrleaf/openkata/internal/board"

// Names of the board's fields, as the card sync writes them.
const (
	FieldStatus    = "Status"
	FieldDepth     = "Depth"
	FieldStart     = "Start date"
	FieldMerged    = "Merged"
	FieldSpec      = "Spec"
	FieldBranch    = "Branch"
	FieldPR        = "Pull request"
	FieldTokens    = "Tokens"
	FieldCost      = "Token cost (USD)"
	FieldModels    = "Models"
	FieldRunTime   = "Run time (minutes)"
	StatusBacklog  = "Backlog"
	statusPlanning = "Planning"
	statusBuilding = "Building"
	statusVerify   = "Verifying"
	statusPR       = "Pull request"
	statusDone     = "Done"
	statusFailed   = "Failed"
)

// BoardLayout is the board kobo keeps its cards on.
var BoardLayout = board.Layout{
	Repo: "tovrleaf/openkata",
	Fields: []board.FieldSpec{
		{Name: FieldStatus, Type: board.TypeSelect, Options: []board.SelectOption{
			{Name: StatusBacklog, Color: "GRAY", Description: "Not started yet"},
			{Name: statusPlanning, Color: "BLUE", Description: "kobo new ran; the spec is being written"},
			{Name: statusBuilding, Color: "YELLOW", Description: "Plan approved; apprentices are building"},
			{Name: statusVerify, Color: "ORANGE", Description: "make ci, the verifier and the reviewer"},
			{Name: statusPR, Color: "PURPLE", Description: "Waiting for review and merge"},
			{Name: statusDone, Color: "GREEN", Description: "Merged"},
			{Name: statusFailed, Color: "RED", Description: "Stopped; needs you"},
		}},
		{Name: FieldDepth, Type: board.TypeSelect, OldName: "Size", Options: []board.SelectOption{
			{Name: "Quick", Color: "GREEN"},
			{Name: "Standard", Color: "PURPLE"},
			{Name: "Deep", Color: "RED"},
		}},
		{Name: FieldStart, Type: board.TypeDate},
		{Name: FieldMerged, Type: board.TypeDate, OldName: "Target date"},
		{Name: FieldSpec, Type: board.TypeNumber},
		{Name: FieldBranch, Type: board.TypeText},
		{Name: FieldPR, Type: board.TypeText},
		{Name: FieldTokens, Type: board.TypeNumber},
		{Name: FieldCost, Type: board.TypeNumber},
		{Name: FieldModels, Type: board.TypeText},
		{Name: FieldRunTime, Type: board.TypeNumber},
	},
	Views: []board.ViewSpec{
		{
			Name: "Board", Layout: board.LayoutBoard, Column: FieldStatus,
			Fields: []string{"Title", FieldStatus, FieldDepth, FieldSpec, FieldTokens, FieldRunTime},
		},
		{
			Name: "Specs", Layout: board.LayoutTable, Sort: FieldSpec, Group: FieldStatus,
			Fields: []string{
				"Title", FieldStatus, FieldDepth, FieldStart, FieldMerged, FieldSpec,
				FieldBranch, FieldPR, FieldTokens, FieldCost, FieldModels, FieldRunTime,
			},
		},
		{Name: "Roadmap", Layout: board.LayoutRoadmap, Dates: []string{FieldStart, FieldMerged}},
	},
}
