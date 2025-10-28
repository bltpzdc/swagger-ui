package model

type Metadata struct {
	DateSent string
}

type AnalyzerExecution struct {
	Id         int
	Metadata   Metadata
	LogFile    string
	FoundTests []Test
}

type FsOperation struct {
	Type   string
	Params map[string]any
}

type FsOperationResult interface{}

type Test struct {
	TestContent []FsOperation
	Executions  []FileSystemExecution
}

type FileSystemExecution struct {
	FileSystem      string
	ExecutionResult []FsOperationResult
}
