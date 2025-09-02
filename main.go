package main

import (
	"encoding/xml"
	"fmt"
	"log"
	"os"

	"gox3d/x3d" // Assumes your module is named x3d-go-tester
)

// Helper functions to create pointers for attribute values
func stringPtr(s string) *string { return &s }
func boolPtr(b bool) *bool       { return &b }
func int32Ptr(i int32) *int32    { return &i }

func main() {
	fmt.Println("--- Building and Testing an X3D Scene in Go ---")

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

	// FIX: Create a value of the named type x3d.MFColor, then take its address.
	skyColorValue := x3d.MFColor{{0.1, 0.3, 0.7}}
	background := &x3d.Background{
		SkyColor: &skyColorValue,
	}

	// FIX: Create a value of the named type x3d.SFVec3f, then take its address.
	viewpointPosition := x3d.SFVec3f{0, 0, 10}
	viewpoint := &x3d.Viewpoint{
		Description: stringPtr("Default View"),
		Position:    &viewpointPosition,
	}

	// FIX: Create values of the named types and take their addresses.
	transformTranslation := x3d.SFVec3f{0, 1, -3}
	transformRotation := x3d.SFRotation{0, 1, 0, 0.785}
	matDiffuseColor := x3d.SFColor{1, 0.5, 0.2}
	matSpecularColor := x3d.SFColor{0.8, 0.8, 0.8}
	boxSize := x3d.SFVec3f{1.5, 1.5, 1.5}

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

	sceneRoot.Scene.Children = []x3d.X3DChildNode{
		&x3d.WorldInfo{Title: stringPtr("My Go Scene")},
		background,
		viewpoint,
		boxTransform,
	}

	// --- Validate the Scene ---
	fmt.Println("\n--- Validating the generated scene ---")
	err := sceneRoot.Scene.Validate()
	if err != nil {
		log.Fatalf("Scene validation failed: %v", err)
	}
	fmt.Println("✅ Scene validation successful!")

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

	// --- Save to File ---
	filename := "scene.x3d"
	err = os.WriteFile(filename, output, 0644)
	if err != nil {
		log.Fatalf("Failed to write to file %s: %v", filename, err)
	}
	fmt.Printf("\n✅ Scene successfully written to %s\n", filename)
	fmt.Printf("   You can view the generated XML below:\n\n%s\n", string(output))
}
