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
		var ir *intermediate.Namespace
		var err error
		ext := filepath.Ext(source)
		switch ext {
		case ".ksl":
			file, openErr := openRead(source)
			if openErr != nil {
				return openErr
			}
			defer file.Close()

			ir, err = ksl.Compile(file)
			if err != nil {
				if errors.Is(err, ksl.ErrSyntaxError) {
					return fmt.Errorf("%w:\nfile %s", err, source)
				}
				return err
			}
		case ".json":
			file, openErr := openRead(source)
			if openErr != nil {
				return openErr
			}
			defer file.Close()

			ir, err = intermediate.Load(file)
			if err != nil {
				return err
			}
		default:
			return fmt.Errorf("unsupported source extension %q", ext)
		}

		namespace, err := ir.ToSemantic()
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

	file, err := openWrite(outPath)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = io.WriteString(file, generated)
	return err
}

func compileToIL(source string, output *string) error {
	in, err := openRead(source)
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

	file, err := openWrite(outPath)
	if err != nil {
		return err
	}
	defer file.Close()

	return intermediate.Store(ir, file)
}

func changeExtension(path, newExt string) string {
	ext := filepath.Ext(path)
	path = strings.TrimSuffix(path, ext)
	return path + newExt
}

func openRead(file string) (*os.File, error) {
	return os.Open(file)
}

func openWrite(file string) (*os.File, error) {
	return os.OpenFile(file, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
}
