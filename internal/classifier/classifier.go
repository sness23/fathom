package classifier

import (
	"path/filepath"
	"strings"

	"github.com/sness23/fathom/internal/db"
	"github.com/sness23/fathom/internal/scanner"
)

// Technique constants
const (
	TechniqueXRay   = "xray_crystallography"
	TechniqueCryoEM = "cryo_em"
	TechniqueNMR    = "nmr"
	TechniqueOmics  = "omics"
	TechniqueOther  = "other"
)

// Classification tags
const (
	TagStructureFactors      = "structure_factors"
	TagProteinStructure      = "protein_structure"
	TagElectronDensity       = "electron_density"
	TagParticleImages        = "particle_images"
	TagSequenceData          = "sequence_data"
	TagFragmentScreen        = "possible_fragment_screen"
	TagLigandComplex         = "protein_ligand_complexes"
	TagHighResolution        = "high_resolution"
	TagMediumResolution      = "medium_resolution"
	TagLowResolution         = "low_resolution"
	Tag3DClassification      = "3d_classification_runs"
	TagHighParticleCount     = "high_particle_count"
	TagComputationalAnalysis = "computational_analysis"
)

// Dataset represents a grouped collection of related files
type Dataset struct {
	ID          string
	ProjectHint string
	Technique   string
	Tags        []string
	FileCounts  map[string]int64
	TotalBytes  int64
	FileIDs     []int64
}

// Classifier performs rule-based classification of scientific data
type Classifier struct {
	database *db.DB
}

// New creates a new Classifier
func New(database *db.DB) *Classifier {
	return &Classifier{
		database: database,
	}
}

// ClassifyAll classifies all files in the database and groups them into datasets
func (c *Classifier) ClassifyAll() ([]*Dataset, error) {
	// Get all files grouped by project
	projects, err := c.database.GetProjects()
	if err != nil {
		return nil, err
	}

	var datasets []*Dataset

	for _, project := range projects {
		files, err := c.database.GetFilesByProject(project)
		if err != nil {
			continue
		}

		if len(files) == 0 {
			continue
		}

		dataset := c.classifyFileGroup(project, files)
		if dataset != nil {
			datasets = append(datasets, dataset)
		}
	}

	return datasets, nil
}

// classifyFileGroup classifies a group of files from the same project
func (c *Classifier) classifyFileGroup(project string, files []*db.FileRecord) *Dataset {
	dataset := &Dataset{
		ID:          generateDatasetID(project),
		ProjectHint: project,
		FileCounts:  make(map[string]int64),
		Tags:        []string{},
	}

	// Count files by type
	for _, f := range files {
		dataset.FileCounts[f.Type]++
		dataset.TotalBytes += f.SizeBytes
		dataset.FileIDs = append(dataset.FileIDs, f.ID)
	}

	// Determine primary technique
	dataset.Technique = c.determineTechnique(dataset.FileCounts)

	// Add tags based on file types and patterns
	dataset.Tags = c.generateTags(files, dataset.FileCounts)

	// Store classifications in database
	for _, f := range files {
		classification := &db.Classification{
			Level:      "file",
			Label:      dataset.Technique,
			Confidence: c.calculateConfidence(f.Type, dataset.Technique),
			Tags:       c.getFileTags(f),
		}

		classID, err := c.database.InsertClassification(classification)
		if err == nil {
			c.database.UpdateFileClassification(f.ID, classID)
		}
	}

	return dataset
}

// determineTechnique determines the primary experimental technique
func (c *Classifier) determineTechnique(fileCounts map[string]int64) string {
	// X-ray crystallography indicators
	xrayScore := fileCounts[scanner.TypeMTZ]*10 + fileCounts[scanner.TypeCIF]*5 + fileCounts[scanner.TypePDB]*3

	// Cryo-EM indicators
	cryoScore := fileCounts[scanner.TypeMRC]*10 + fileCounts[scanner.TypeSTAR]*8

	// Omics indicators
	omicsScore := fileCounts[scanner.TypeFASTA]*10 + fileCounts[scanner.TypeFASTQ]*10 + fileCounts[scanner.TypeHDF5]*5

	// Return the highest scoring technique
	if xrayScore > cryoScore && xrayScore > omicsScore && xrayScore > 0 {
		return TechniqueXRay
	}
	if cryoScore > xrayScore && cryoScore > omicsScore && cryoScore > 0 {
		return TechniqueCryoEM
	}
	if omicsScore > 0 {
		return TechniqueOmics
	}

	return TechniqueOther
}

// generateTags generates tags for a dataset based on its files
func (c *Classifier) generateTags(files []*db.FileRecord, fileCounts map[string]int64) []string {
	tags := []string{}

	// Structure factor related tags
	if fileCounts[scanner.TypeMTZ] > 0 {
		tags = append(tags, TagStructureFactors)
	}

	// Protein structure tags
	if fileCounts[scanner.TypePDB] > 0 || fileCounts[scanner.TypeCIF] > 0 {
		tags = append(tags, TagProteinStructure)
	}

	// Cryo-EM specific tags
	if fileCounts[scanner.TypeMRC] > 0 {
		tags = append(tags, TagElectronDensity)
	}
	if fileCounts[scanner.TypeSTAR] > 0 {
		tags = append(tags, Tag3DClassification)
	}
	if fileCounts[scanner.TypeMRC] > 100 {
		tags = append(tags, TagHighParticleCount)
	}

	// Sequence data tags
	if fileCounts[scanner.TypeFASTA] > 0 || fileCounts[scanner.TypeFASTQ] > 0 {
		tags = append(tags, TagSequenceData)
	}

	// Fragment screen detection (many MTZ files with similar names)
	if fileCounts[scanner.TypeMTZ] > 20 {
		tags = append(tags, TagFragmentScreen)
	}

	// Ligand complex detection (look for patterns in filenames)
	if c.detectLigandComplexes(files) {
		tags = append(tags, TagLigandComplex)
	}

	// Computational analysis (notebooks present)
	if fileCounts[scanner.TypeNotebook] > 0 {
		tags = append(tags, TagComputationalAnalysis)
	}

	return tags
}

// detectLigandComplexes looks for patterns suggesting ligand-bound structures
func (c *Classifier) detectLigandComplexes(files []*db.FileRecord) bool {
	ligandPatterns := []string{
		"ligand", "complex", "bound", "inhibitor", "agonist", "antagonist",
		"compound", "drug", "fragment", "apo", "holo",
	}

	count := 0
	for _, f := range files {
		name := strings.ToLower(filepath.Base(f.Path))
		for _, pattern := range ligandPatterns {
			if strings.Contains(name, pattern) {
				count++
				break
			}
		}
	}

	// If more than 20% of files have ligand-related names
	return count > 0 && float64(count)/float64(len(files)) > 0.2
}

// calculateConfidence calculates classification confidence based on file type
func (c *Classifier) calculateConfidence(fileType, technique string) float64 {
	// High confidence for definitive file types
	switch technique {
	case TechniqueXRay:
		if fileType == scanner.TypeMTZ {
			return 0.95
		}
		if fileType == scanner.TypeCIF || fileType == scanner.TypePDB {
			return 0.85
		}
	case TechniqueCryoEM:
		if fileType == scanner.TypeMRC || fileType == scanner.TypeSTAR {
			return 0.90
		}
	case TechniqueOmics:
		if fileType == scanner.TypeFASTA || fileType == scanner.TypeFASTQ {
			return 0.95
		}
		if fileType == scanner.TypeHDF5 {
			return 0.70
		}
	}
	return 0.50
}

// getFileTags returns tags specific to a single file
func (c *Classifier) getFileTags(f *db.FileRecord) []string {
	tags := []string{}

	switch f.Type {
	case scanner.TypeMTZ:
		tags = append(tags, TagStructureFactors)
	case scanner.TypePDB, scanner.TypeCIF:
		tags = append(tags, TagProteinStructure)
	case scanner.TypeMRC:
		tags = append(tags, TagElectronDensity)
	case scanner.TypeFASTA, scanner.TypeFASTQ:
		tags = append(tags, TagSequenceData)
	}

	return tags
}

// generateDatasetID creates a unique identifier for a dataset
func generateDatasetID(project string) string {
	// Simple ID based on project name
	safe := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			return r
		}
		return '-'
	}, project)

	return "proj-" + strings.ToLower(safe)
}
