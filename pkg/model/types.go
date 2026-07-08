package model

type InferenceServiceInfo struct {
	Name           string
	Namespace      string
	ModelFormat    string
	StorageURI     string
	Runtime        string
	GPURequests    string
	CPURequests    string
	MemoryRequests string
	DeploymentMode string
	Ready          bool
	ModelState     string
}

type ServingRuntimeInfo struct {
	Name                  string
	Namespace             string
	ContainerImage        string
	SupportedModelFormats []string
	APIProtocol           string
	TemplateName          string
}
