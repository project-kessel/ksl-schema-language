package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"flag"

	"github.com/authzed/spicedb/pkg/schemadsl/generator"
	"github.com/project-kessel/ksl-schema-language/internal/semantic"
	"github.com/project-kessel/ksl-schema-language/pkg/intermediate"
	"github.com/project-kessel/ksl-schema-language/pkg/ksl"
)

func main() {
	toCompile := flag.String("c", "", "A KSL source file to be compiled to an intermediate representation")
	output := flag.String("o", "", "The output file to write.")

	flag.Parse()
	if toCompile != nil && *toCompile == "" {
		toCompile = nil
	}
	if output != nil && *output == "" {
		output = nil
	}

	if toCompile != nil {
		err := compileToIL(*toCompile, output)
		if err != nil {
			fmt.Printf("Failed to compile: %s\n", err)
			os.Exit(1)
		}
		return
	}

	err := build(flag.Args(), output)
	if err != nil {
		fmt.Printf("Error: %s\n", err.Error())
		os.Exit(1)
	}
}

func build(sources []string, output *string) error {
	if len(sources) == 0 {
		return errors.New("no source files specified")
	}

	schema := semantic.NewSchema()

	for _, source := range sources {
		namespace, err := loadNamespace(source)
		if err != nil {
			return err
		}

		err = schema.AddNamespace(namespace)
		if err != nil {
			return err
		}
	}

	err := schema.ApplyExtensions()
	if err != nil {
		return err
	}

	definitions, err := schema.ToZanzibar()
	if err != nil {
		return err
	}

	generated, _, err := generator.GenerateSchema(context.Background(), definitions)
	if err != nil {
		return err
	}

	outPath := "schema.zed"
	if output != nil {
		outPath = *output
	}

	return os.WriteFile(outPath, []byte(generated), 0644)
}

func loadNamespace(source string) (*semantic.Namespace, error) {
	var load func(io.Reader) (*intermediate.Namespace, error)
	switch ext := filepath.Ext(source); ext {
	case ".ksl":
		load = ksl.Compile
	case ".json":
		load = intermediate.Load
	default:
		return nil, fmt.Errorf("unsupported source extension %q", ext)
	}

	file, err := os.Open(source)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	ir, err := load(file)
	if err != nil {
		if errors.Is(err, ksl.ErrSyntaxError) {
			return nil, fmt.Errorf("%w:\nfile %s", err, source)
		}
		return nil, err
	}

	return ir.ToSemantic()
}

func compileToIL(source string, output *string) error {
	in, err := os.Open(source)
	if err != nil {
		return err
	}
	defer in.Close()

	ir, err := ksl.Compile(in)
	if err != nil {
		return err
	}

	outPath := changeExtension(source, ".json")
	if output != nil {
		outPath = *output
	}

	file, err := os.OpenFile(outPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}

	err = intermediate.Store(ir, file)
	if cerr := file.Close(); err == nil {
		err = cerr
	}
	return err
}

func changeExtension(path, newExt string) string {
	ext := filepath.Ext(path)
	path = strings.TrimSuffix(path, ext)
	return path + newExt
}
