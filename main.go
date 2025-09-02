package main

import (
	"encoding/xml"
	"fmt"
	"log"
	"os"

	"gox3d/x3d"
)

// stringPtr is a helper function to easily create a pointer to a string.
// This is useful because many X3D attributes are defined as *string.
func stringPtr(s string) *string {
	return &s
}

// boolPtr is a helper function to create a pointer to a boolean.
func boolPtr(b bool) *bool {
	return &b
}

// float32Ptr is a helper function to create a pointer to a float32.
func float32Ptr(f float32) *float32 {
	return &f
}

func main() {
	fmt.Println("--- Building and Testing an X3D Scene in Go ---")

	// 1. Create the top-level X3D element
	// =======================================
	sceneRoot := &x3d.X3D{
		Profile: stringPtr("Immersive"),
		Version: stringPtr("4.0"),
		Head: &x3d.Head{
			// Add metadata and components to the <head> section
			Metas: []*x3d.Meta{
				{Name: stringPtr("title"), Content: stringPtr("MyGoScene.x3d")},
				{Name: stringPtr("creator"), Content: stringPtr("Go X3D Generator Test")},
				{Name: string_ptr("description"), Content: string_ptr("A simple scene created programmatically with Go.")},
			},
			Components: []*x3d.Component{
				{Name: stringPtr("Navigation"), Level: int32Ptr(3)},
			},
		},
		Scene: &x3d.Scene{},
	}

	// 2. Build the Scene Graph
	// =======================================
	// We will create a simple scene with a colored box, a background, and a viewpoint.

	// A blue Background node
	background := &x3d.Background{
		SkyColor: &[][3]float32{{0.1, 0.3, 0.7}}, // MFColor
	}

	// A default Viewpoint
	viewpoint := &x3d.Viewpoint{
		Description: stringPtr("Default View"),
		Position:    &[3]float32{0, 0, 10}, // SFVec3f
	}

	// A Transform node to position our shape
	boxTransform := &x3d.Transform{
		Translation: &[3]float32{0, 1, -3}, // SFVec3f
		Rotation:    &[4]float32{0, 1, 0, 0.785}, // SFRotation
		Children: []x3d.X3DChildNode{
			// The Shape node contains geometry and appearance
			&x3d.Shape{
				// The Appearance node defines the look (material, texture)
				Appearance: &x3d.Appearance{
					// The Material node defines color and surface properties
					Material: &x3d.Material{
						DiffuseColor: &[3]float32{1, 0.5, 0.2}, // SFColor (Orange)
						SpecularColor: &[3]float32{0.8, 0.8, 0.8},
					},
				},
				// The Geometry node defines the shape
				Geometry: &x3d.Box{
					Solid: boolPtr(true),
					Size:  &[3]float32{1.5, 1.5, 1.5}, // SFVec3f
				},
			},
		},
	}

	// Add the created nodes as children of the Scene
	sceneRoot.Scene.Children = []x3d.X3DChildNode{
		&x3d.WorldInfo{Title: stringPtr("My Go Scene")},
		background,
		viewpoint,
		boxTransform,
	}

	// 3. Validate the Scene
	// =======================================
	fmt.Println("\n--- Validating the generated scene ---")
	err := sceneRoot.Scene.Validate()
	if err != nil {
		log.Fatalf("Scene validation failed: %v", err)
	}
	fmt.Println("✅ Scene validation successful!")

	// 4. Test Error Handling with an Invalid Node
	// =======================================
	fmt.Println("\n--- Testing validation of an invalid node ---")
	invalidShape := &x3d.Shape{
		CoreX3DNode: x3d.CoreX3DNode{
			DEF: stringPtr("MyShape"),
			USE: stringPtr("MyShape"), // Invalid: DEF and USE cannot be on the same node
		},
	}
	err = invalidShape.Validate()
	if err != nil {
		fmt.Printf("✅ Correctly detected invalid node: %v\n", err)
	} else {
		log.Fatalf("Validation failed to detect an invalid node!")
	}

	// 5. Serialize the Valid Scene to XML
	// =======================================
	fmt.Println("\n--- Serializing scene to XML ---")
	output, err := xml.MarshalIndent(sceneRoot, "", "  ")
	if err != nil {
		log.Fatalf("XML Marshaling failed: %v", err)
	}

	// Print to console
	fmt.Println("Generated X3D XML:")
	fmt.Println(string(output))

	// 6. Save to File
	// =======================================
	filename := "scene.x3d"
	err = os.WriteFile(filename, output, 0644)
	if err != nil {
		log.Fatalf("Failed to write to file %s: %v", filename, err)
	}
	fmt.Printf("\n✅ Scene successfully written to %s\n", filename)
	fmt.Println("You can open this file with an X3D viewer like H3DViewer or view3dscene.")
}
