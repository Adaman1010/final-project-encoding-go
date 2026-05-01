package encoding

import (
	"encoding/json"
	"os"

	"github.com/hive-bootcamp/final-project-encoding-go/models"
	"gopkg.in/yaml.v3"
)

// JSONData тип для перекодирования из JSON в YAML
type JSONData struct {
	DockerCompose *models.DockerCompose
	FileInput     string
	FileOutput    string
}

// YAMLData тип для перекодирования из YAML в JSON
type YAMLData struct {
	DockerCompose *models.DockerCompose
	FileInput     string
	FileOutput    string
}

// MyEncoder интерфейс для структур YAMLData и JSONData
type MyEncoder interface {
	Encoding() error
}

// Encoding перекодирует файл из JSON в YAML
func (j *JSONData) Encoding() error { // метод для JSONData: перекодирует JSON в YAML
	formData, err := os.ReadFile(j.FileInput) // читаем входной JSON-файл
	if err != nil {
		return err
	} // если при чтении файла произошла ошибка
	// возвращаем ошибку

	var dockerCompose models.DockerCompose // создаём пустую структуру DockerCompose

	err = json.Unmarshal(formData, &dockerCompose) // превращаем JSON-данные в Go-структуру
	if err != nil {
		return err
	} // если JSON неправильный или не подходит под структуру
	// возвращаем ошибку

	outputData, err := yaml.Marshal(&dockerCompose)
	if err != nil {
		return err
	}
	// превращаем Go-структуру в YAML
	// если не получилось создать YAML
	// возвращаем ошибку

	err = os.WriteFile(j.FileOutput, outputData, 0644)
	if err != nil {
		return err
	}
	// записываем YAML в выходной файл
	// если файл не удалось записать
	// возвращаем ошибку

	j.DockerCompose = &dockerCompose
	// сохраняем результат в поле DockerCompose
	return nil
}
func (j *YAMLData) Encoding() error {
	// читаем входной YAML-файл
	// если при чтении файла произошла ошибка
	// возвращаем ошибку
	formData, err := os.ReadFile(j.FileInput) // читаем входной JSON-файл
	if err != nil {
		return err
	}
	// создаём пустую структуру DockerCompose
	var dockerCompose models.DockerCompose
	// превращаем YAML-данные в Go-структуру
	// если YAML неправильный или не подходит под структуру
	// возвращаем ошибку
	err = yaml.Unmarshal(formData, &dockerCompose)
	if err != nil {
		return err
	}

	// превращаем Go-структуру в красивый JSON с отступами
	// если не получилось создать JSON
	// возвращаем ошибку
	outputData, err := json.MarshalIndent(&dockerCompose, "", " ")
	if err != nil {
		return err
	}
	// записываем JSON в выходной файл // err := os.WriteFile("test.txt", []byte("Hello"), 0644)
	// если файл не удалось записать
	// возвращаем ошибку
	err = os.WriteFile(j.FileOutput, outputData, 0644)
	if err != nil {
		return err
	}
	// сохраняем результат в поле DockerCompose
	j.DockerCompose = &dockerCompose
	// ошибок нет
	return nil

}
