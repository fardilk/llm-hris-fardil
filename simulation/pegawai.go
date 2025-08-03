package main

import (
	"fmt"

	prompt "github.com/fardilk/llm-hris-fardil/prompt"
)

func main() {
	userPrompt := "tambah pegawai baru bernama Siti Nurhaliza sebagai Software Engineer di departemen IT"

	// 1. Prompt filtering
	if !prompt.IsPromptRelevant(userPrompt) {
		fmt.Println("Maaf, permintaan Anda tidak relevan dengan sistem HRIS.")
		return
	}

	// 2. Endpoint mapping
	endpoint := prompt.ShouldTriggerEndpoint(userPrompt)
	if endpoint == "" {
		fmt.Println("Maaf, permintaan Anda tidak dikenali sebagai aksi HRIS yang valid.")
		return
	}
	fmt.Println("Aksi terdeteksi:", endpoint)

	// 3. Agentic verification
	verifyMsg := prompt.AgenticVerify("tambah pegawai")
	fmt.Println(verifyMsg)

	// Simulate HR response
	userConfirm := "ya" // (change to "tidak" to simulate rejection)
	if userConfirm != "ya" {
		fmt.Println("Silakan masukkan topik baru.")
		return
	}

	// 4. Strict context building
	employeeNames := []string{"Siti Nurhaliza"}
	extra := map[string]string{"Jabatan": "Software Engineer", "Departemen": "IT"}
	ctx := prompt.BuildContext(employeeNames, extra)
	fmt.Println("Konteks yang dikirim ke LLM:")
	fmt.Println(ctx)

	// 5. Simulate backend action
	fmt.Println("Pegawai Siti Nurhaliza berhasil ditambahkan sebagai Software Engineer di departemen IT.")
}
