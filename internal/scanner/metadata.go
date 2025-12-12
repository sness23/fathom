package scanner

import (
	"bufio"
	"bytes"
	"os"
	"path/filepath"
	"strings"

	"github.com/h2non/filetype"
)

// FileType constants for scientific data types
const (
	TypeMTZ       = "mtz"        // Crystallography reflection data
	TypeCIF       = "cif"        // Crystallographic Information File
	TypePDB       = "pdb"        // Protein Data Bank format
	TypeMRC       = "mrc"        // Cryo-EM map format
	TypeSTAR      = "star"       // RELION/CryoSPARC star files
	TypeFASTA     = "fasta"      // Sequence data
	TypeFASTQ     = "fastq"      // Sequence data with quality
	TypeHDF5      = "hdf5"       // Hierarchical Data Format
	TypeNotebook  = "notebook"   // Jupyter notebooks
	TypeImage     = "image"      // Generic images
	TypeText      = "text"       // Text files
	TypeBinary    = "binary"     // Unknown binary
	TypeOther     = "other"      // Other/unknown
)

// FileMetadata holds extracted metadata for a file
type FileMetadata struct {
	Path        string
	Type        string
	Mime        string
	SizeBytes   int64
	Mtime       int64
	Ctime       int64
	ProjectHint string
}

// ExtractMetadata extracts metadata from a file
func ExtractMetadata(path string, info os.FileInfo) (*FileMetadata, error) {
	meta := &FileMetadata{
		Path:      path,
		SizeBytes: info.Size(),
		Mtime:     info.ModTime().Unix(),
		Ctime:     info.ModTime().Unix(), // Go doesn't expose ctime easily
	}

	// Determine file type
	meta.Type, meta.Mime = detectFileType(path, info)

	// Extract project hint from directory structure
	meta.ProjectHint = extractProjectHint(path)

	return meta, nil
}

// detectFileType determines the file type from extension and magic bytes
func detectFileType(path string, info os.FileInfo) (string, string) {
	ext := strings.ToLower(filepath.Ext(path))

	// First, check by extension for known scientific formats
	switch ext {
	case ".mtz":
		return TypeMTZ, "application/x-mtz"
	case ".cif", ".mmcif":
		return TypeCIF, "chemical/x-cif"
	case ".pdb", ".ent":
		return TypePDB, "chemical/x-pdb"
	case ".mrc", ".mrcs", ".map":
		return TypeMRC, "application/x-mrc"
	case ".star":
		return TypeSTAR, "application/x-star"
	case ".fasta", ".fa", ".fna", ".faa":
		return TypeFASTA, "application/x-fasta"
	case ".fastq", ".fq":
		return TypeFASTQ, "application/x-fastq"
	case ".h5", ".hdf5", ".hdf":
		return TypeHDF5, "application/x-hdf5"
	case ".ipynb":
		return TypeNotebook, "application/x-ipynb+json"
	}

	// For unknown extensions, try magic byte detection
	file, err := os.Open(path)
	if err != nil {
		return TypeOther, ""
	}
	defer file.Close()

	// Read first 512 bytes for magic detection
	head := make([]byte, 512)
	n, err := file.Read(head)
	if err != nil || n == 0 {
		return TypeOther, ""
	}
	head = head[:n]

	// Try filetype library first
	kind, _ := filetype.Match(head)
	if kind != filetype.Unknown {
		mime := kind.MIME.Value
		if strings.HasPrefix(mime, "image/") {
			return TypeImage, mime
		}
		return kind.Extension, mime
	}

	// Check for specific magic bytes for scientific formats
	if isMTZMagic(head) {
		return TypeMTZ, "application/x-mtz"
	}
	if isMRCMagic(head) {
		return TypeMRC, "application/x-mrc"
	}
	if isHDF5Magic(head) {
		return TypeHDF5, "application/x-hdf5"
	}

	// Check if it looks like text (FASTA, PDB, CIF, STAR are text-based)
	if isTextFile(head) {
		// Try to identify text-based scientific formats
		if isFASTAContent(head) {
			return TypeFASTA, "application/x-fasta"
		}
		if isPDBContent(head) {
			return TypePDB, "chemical/x-pdb"
		}
		if isCIFContent(head) {
			return TypeCIF, "chemical/x-cif"
		}
		if isSTARContent(head) {
			return TypeSTAR, "application/x-star"
		}
		return TypeText, "text/plain"
	}

	return TypeBinary, "application/octet-stream"
}

// Magic byte detection functions

func isMTZMagic(head []byte) bool {
	// MTZ files have "MTZ " at bytes 0-3
	return len(head) >= 4 && string(head[0:4]) == "MTZ "
}

func isMRCMagic(head []byte) bool {
	// MRC files have specific header structure
	// Machine stamp at bytes 212-215 is typically 68 65 (0x44 0x41 or 0x44 0x44)
	if len(head) < 216 {
		return false
	}
	// Check for MRC2014 stamp at offset 208
	if len(head) >= 212 && string(head[208:212]) == "MAP " {
		return true
	}
	return false
}

func isHDF5Magic(head []byte) bool {
	// HDF5 files start with magic bytes 89 48 44 46 0d 0a 1a 0a
	hdf5Magic := []byte{0x89, 0x48, 0x44, 0x46, 0x0d, 0x0a, 0x1a, 0x0a}
	return len(head) >= 8 && bytes.Equal(head[0:8], hdf5Magic)
}

func isTextFile(head []byte) bool {
	// Check if content appears to be text (no null bytes in reasonable portion)
	for _, b := range head {
		if b == 0 {
			return false
		}
	}
	return true
}

func isFASTAContent(head []byte) bool {
	// FASTA starts with > followed by header
	return len(head) > 0 && head[0] == '>'
}

func isPDBContent(head []byte) bool {
	// PDB files typically start with HEADER, ATOM, HETATM, or REMARK
	s := string(head)
	return strings.HasPrefix(s, "HEADER") ||
		strings.HasPrefix(s, "ATOM") ||
		strings.HasPrefix(s, "HETATM") ||
		strings.HasPrefix(s, "REMARK")
}

func isCIFContent(head []byte) bool {
	// CIF files start with data_ or # comments
	s := strings.TrimSpace(string(head))
	return strings.HasPrefix(s, "data_") ||
		strings.HasPrefix(s, "#") ||
		strings.Contains(s, "_cell.") ||
		strings.Contains(s, "_atom_site.")
}

func isSTARContent(head []byte) bool {
	// STAR files contain data_ blocks and loop_ keywords
	s := string(head)
	return strings.Contains(s, "data_") && strings.Contains(s, "loop_")
}

// extractProjectHint derives a project name from the directory structure
func extractProjectHint(path string) string {
	dir := filepath.Dir(path)
	parts := strings.Split(dir, string(os.PathSeparator))

	// Find a meaningful directory name (skip generic ones)
	genericDirs := map[string]bool{
		"data": true, "raw": true, "processed": true, "output": true,
		"results": true, "tmp": true, "temp": true, "home": true,
	}

	// Walk from deepest to root, looking for a meaningful name
	for i := len(parts) - 1; i >= 0; i-- {
		name := strings.ToLower(parts[i])
		if name != "" && !genericDirs[name] && len(name) > 2 {
			return parts[i]
		}
	}

	// Fallback to parent directory
	if len(parts) > 0 {
		return parts[len(parts)-1]
	}
	return "unknown"
}

// ReadFirstLines reads the first N lines of a text file
func ReadFirstLines(path string, n int) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() && len(lines) < n {
		lines = append(lines, scanner.Text())
	}
	return lines, scanner.Err()
}
