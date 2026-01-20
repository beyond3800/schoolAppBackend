package lib

import (
	"fmt"
	"os"
	"strings"
	"text/template"
)

func GenerateTemplate(name string, templateName string) error {
	// Parse the template file
	type templateDatas struct{
		Name string
	}
	templateContent := fmt.Sprintf("./templates/%s.tmpl",strings.ToLower(templateName))
	tmpl, err := template.ParseFiles(templateContent)
	if err != nil {
		return err
	}

	// Set the output file path
	var folderName string
	if strings.HasSuffix(templateName,"y"){
		base := templateName[:len(templateName)-1]
		folderName = base +"ies"
	}else{
		folderName = templateName+"s"
	}
	
	fileName := fmt.Sprintf("./%s/%s.go", folderName, name)
	// fileName = strings.ToUpper(string(name[0]))+string(name[1:])
	file, err := os.Create(fileName)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	// Fill in the template and write the file
	data :=  templateDatas{Name:strings.Title(name)}
	return tmpl.Execute(file, data)
}

