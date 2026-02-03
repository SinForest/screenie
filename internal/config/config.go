package config

type Profile struct {
	Name    string   `json:"name"`
	Outputs []Output `json:"outputs"`
	// Primary is the reference name of the primary input.
	Primary string `json:"primary"`
}

type Config struct {
	References map[string]PhysicalMonitor `json:"references"`
	Profiles   []Profile                  `json:"profiles"`
}
