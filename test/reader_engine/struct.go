package main

type Scene struct {
	SceneID   int       `yaml:"scene_id"`
	SceneName string    `yaml:"scene_name"`
	Commands  []Command `yaml:"commands"`
}

type Command struct {
	Type  string `yaml:"type"`
	Text  string `yaml:"text"`
	Image string `yaml:"image"`
	Audio string `yaml:"audio"`
}
