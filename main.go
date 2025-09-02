package main

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"gox3d/x3d" // Assumes your module is named x3d-go-tester

	// Imports for the CGo-based libxml2 wrapper
	"github.com/lestrrat-go/libxml2"
	"github.com/lestrrat-go/libxml2/xsd"
)

// Helper functions...
func stringPtr(s string) *string { return &s }
func boolPtr(b bool) *bool       { return &b }
func int32Ptr(i int32) *int32    { return &i }

// downloadSchemaIfNotExists function...
func downloadSchemaIfNotExists(url, filepath string) error {
	if _, err := os.Stat(filepath); err == nil {
		fmt.Printf("Schema file '%s' already exists. Skipping download.\n", filepath)
		return nil
	}
	fmt.Printf("Downloading X3D schema from %s to %s...\n", url, filepath)
	resp, err := http.Get(url)
	if err != nil { return fmt.Errorf("failed to download schema: %w", err) }
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK { return fmt.Errorf("bad status: %s", resp.Status) }
	out, err := os.Create(filepath)
	if err != nil { return fmt.Errorf("failed to create schema file: %w", err) }
	defer out.Close()
	_, err = io.Copy(out, resp.Body)
	if err != nil { return fmt.Errorf("failed to save schema: %w", err) }
	fmt.Println("Schema downloaded successfully.")
	return nil
}

// This validation function is correct. It takes raw XML bytes and validates them.
func validateXMLWithSchema(xmlData []byte, schemaPath string) error {
	// Step 1: Parse the schema file into a Schema object.
	schema, err := xsd.ParseFromFile(schemaPath)
	if err != nil {
		return fmt.Errorf("failed to parse schema file %s: %w", schemaPath, err)
	}
	defer schema.Free()

	// Step 2: Parse the XML data into the library's internal Document object.
	doc, err := libxml2.Parse(xmlData)
	if err != nil {
		return fmt.Errorf("failed to parse XML data: %w", err)
	}
	defer doc.Free()

	// Step 3: Validate the parsed Document against the parsed Schema.
	err = schema.Validate(doc)
	if err != nil {
		return fmt.Errorf("schema validation failed: %w", err)
	}
	return nil
}

// The main function is now restored to its original, correct state.
func main() {
	fmt.Println("--- Building and Testing an X3D Scene in Go ---")

	const schemaURL = "https://www.web3d.org/specifications/x3d-4.0.xsd"
	const schemaFilename = "x3d-4.0.xsd"
	if err := downloadSchemaIfNotExists(schemaURL, schemaFilename); err != nil {
		log.Fatalf("Could not prepare schema file: %v", err)
	}

	sceneRoot := &x3d.X3D{
		Profile: stringPtr("Immersive"),
		Version: stringPtr("4.0"),
		Head: &x3d.Head{
			Metas: []*x3d.Meta{
				{Name: stringPtr("title"), Content: stringPtr("MyGoScene.x3d")},
				{Name: stringPtr("creator"), Content: stringPtr("Go X3D Generator Test")},
			},
			Components: []*x3d.Component{
				{Name: stringPtr("Navigation"), Level: int32Ptr(3)},
			},
		},
		Scene: &x3d.Scene{},
	}

	// --- Build Scene Graph using Correct Custom Types ---
	skyColorValue := x3d.MFColor{{0.1, 0.3, 0.7}}
	background := &x3d.Background{
		SkyColor: &skyColorValue,
	}
	viewpointPosition := x3d.SFVec3f{0, 0, 10}
	viewpoint := &x3d.Viewpoint{
		Description: stringPtr("Default View"),
		Position:    &viewpointPosition,
	}
	transformTranslation := x3d.SFVec3f{0, 1, -3}
	transformRotation := x3d.SFRotation{0, 1, 0, 0.785}
	matDiffuseColor := x3d.SFColor{1, 0.5, 0.2}
	matSpecularColor := x3d.SFColor{0.8, 0.8, 0.8}
	boxSize := x3d.SFVec3f{1.5, 1.5, 1.5}

	// RESTORED: The Children slice correctly uses the gox3d/x3d interface type.
	boxTransform := &x3d.Transform{
		Translation: &transformTranslation,
		Rotation:    &transformRotation,
		Children: []x3d.X3DNode{
			&x3d.Shape{
				Appearance: &x3d.Appearance{
					Material: &x3d.Material{
						DiffuseColor:  &matDiffuseColor,
						SpecularColor: &matSpecularColor,
					},
				},
				Geometry: &x3d.Box{
					Solid: boolPtr(true),
					Size:  &boxSize,
				},
			},
		},
	}

	// RESTORED: This slice is also correctly using the gox3d/x3d type.
	sceneRoot.Scene.Children = []x3d.X3DChildNode{
		&x3d.WorldInfo{Title: stringPtr("My Go Scene")},
		background,
		viewpoint,
		boxTransform,
	}

	// --- Validate the Scene (internal struct validation) ---
	fmt.Println("\n--- Validating the generated scene (internal logic) ---")
	err := sceneRoot.Scene.Validate()
	if err != nil {
		log.Fatalf("Scene validation failed: %v", err)
	}
	fmt.Println("✅ Internal scene validation successful!")

	// --- Test Error Handling ---
	fmt.Println("\n--- Testing validation of an invalid node ---")
	invalidShape := &x3d.Shape{
		CoreX3DNode: x3d.CoreX3DNode{
			DEF: stringPtr("MyShape"),
			USE: stringPtr("MyShape"), // Invalid
		},
	}
	err = invalidShape.Validate()
	if err != nil {
		fmt.Printf("✅ Correctly detected invalid node: %v\n", err)
	} else {
		log.Fatalf("Validation failed to detect an invalid node!")
	}

	// --- Serialize the Valid Scene to XML ---
	fmt.Println("\n--- Serializing scene to XML ---")
	output, err := xml.MarshalIndent(sceneRoot, "", "  ")
	if err != nil {
		log.Fatalf("XML Marshaling failed: %v", err)
	}

	// --- XSD Schema Validation ---
	fmt.Println("\n--- Validating XML against X3D 4.0 Schema (using libxml2) ---")
	err = validateXMLWithSchema(output, schemaFilename)
	if err != nil {
		log.Fatalf("Schema validation failed for generated XML: %v", err)
	}
	fmt.Println("✅ XML is valid against the X3D 4.0 schema!")

	// --- Test XSD failure ---
	fmt.Println("\n--- Testing schema validation of invalid XML ---")
	invalidXML := bytes.Replace(output, []byte(`profile="Immersive"`), []byte(`profle="Immersive"`), 1)
	err = validateXMLWithSchema(invalidXML, schemaFilename)
	if err != nil {
		fmt.Printf("✅ Correctly detected invalid XML via schema validation:\n%v\n", err)
	} else {
		log.Fatal("Schema validation FAILED to detect invalid XML!")
	}

	// --- Save to File ---
	filename := "scene.x3d"
	err = os.WriteFile(filename, output, 0644)
	if err != nil {
		log.Fatalf("Failed to write to file %s: %v", filename, err)
	}
	fmt.Printf("\n✅ Scene successfully written to %s\n", filename)
	fmt.Printf("   You can view the generated XML below:\n\n%s\n", string(output))
}
