module example.com/vulnerable

go 1.23

require gopkg.in/yaml.v3 v3.0.1

replace example.com/localmod => ../localmod
