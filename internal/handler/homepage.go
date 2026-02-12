package handler

import (
	"database/sql"
	"errors"
	"hopefulcraftsv2/internal/db"
	"hopefulcraftsv2/internal/render"
	"hopefulcraftsv2/ui/pages"
	"log"
	"net/http"
	"unicode/utf8"

	"github.com/cloudinary/cloudinary-go/v2"
	"github.com/cloudinary/cloudinary-go/v2/api/uploader"
)

type HomeHandler struct {
	Queries *db.Queries
	Cloud   *cloudinary.Cloudinary
}

// Validator
type Validator interface {
	Validate() map[string]string
}

type HomepageForm struct {
	HeroImageAlt   string
	HeroHeading    string
	HeroSubheading string
}



func (f *HomepageForm) Validate() map[string]string {
	vErrors := make(map[string]string)
	if utf8.RuneCountInString(f.HeroImageAlt) < 5 {
		vErrors["hero_image_alt"] = "Minimum 5 characters required"
	}
	if utf8.RuneCountInString(f.HeroHeading) < 5 {
		vErrors["hero_heading"] = "Minimum 5 characters required"
	}
	if utf8.RuneCountInString(f.HeroSubheading) < 5 {
		vErrors["hero_subheading"] = "Minimum 5 characters required"
	}

	return vErrors
}

// handlers
func (h *HomeHandler) Index(w http.ResponseWriter, r *http.Request) {
	data, err := h.Queries.GetHomepage(r.Context())
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			render.Error(w, r, "No homepage found.", http.StatusNotFound)
			return
		}
		// General error
		render.Error(w, r, "Database failure", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	component := pages.HomeIndex(data)
	component.Render(r.Context(), w)
}

func (h *HomeHandler) Edit(w http.ResponseWriter, r *http.Request) {
	data, err := h.Queries.GetHomepage(r.Context())
	if err != nil {
		component := pages.HomeEdit(db.Homepage{}, nil)
		component.Render(r.Context(), w)
		return
	}

	component := pages.HomeEdit(data, nil)
	component.Render(r.Context(), w)
}

func (h *HomeHandler) Upsert(w http.ResponseWriter, r *http.Request) {
    const maxUploadSize = 10 << 20
    r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)

    if err := r.ParseMultipartForm(maxUploadSize); err != nil {
        http.Error(w, "File too large", http.StatusBadRequest)
        return
    }

    oldData, _ := h.Queries.GetHomepage(r.Context())

    // Map text fields to struct for validation
    form := HomepageForm{
        HeroImageAlt:   r.FormValue("hero_image_alt"),
        HeroHeading:    r.FormValue("hero_heading"),
        HeroSubheading: r.FormValue("hero_subheading"),
    }

    // Run Validation on text fields
    vErrors := form.Validate()
    
    // Check if a file was provided 
    file, _, fileErr := r.FormFile("hero_image")
    
    // If no file and no existing image, add a validation error
    if fileErr != nil && oldData.HeroImage == "" {
        vErrors["hero_image"] = "An image is required"
    }

    if len(vErrors) > 0 {
        w.WriteHeader(http.StatusUnprocessableEntity)
        // Pass oldData so the form stays populated
        pages.HomeEdit(oldData, vErrors).Render(r.Context(), w)
        return
    }

    // VALIDATION PASSED 
    var imagePath = oldData.HeroImage // Default to existing

    if fileErr == nil {
        defer file.Close()
        
        trueVal := true
        uploadResult, err := h.Cloud.Upload.Upload(r.Context(), file, uploader.UploadParams{
            PublicID:   "hero_main",
            Folder:     "hopefulCrafts/homepage",
            Overwrite:  &trueVal,
            Invalidate: &trueVal,
        })

        if err != nil {
            log.Printf("Cloudinary error: %v", err)
            http.Error(w, "Failed to upload image", http.StatusInternalServerError)
            return
        }
        imagePath = uploadResult.SecureURL
    }

    // Save
    err := h.Queries.UpsertHomepage(r.Context(), db.UpsertHomepageParams{
        ID: 1,
        HeroImage:      imagePath,
        HeroImageAlt:   form.HeroImageAlt,
        HeroHeading:    form.HeroHeading,
        HeroSubheading: form.HeroSubheading,
    })

    if err != nil {
        http.Error(w, "Update failed", http.StatusInternalServerError)
        return
    }

    http.Redirect(w, r, "/", http.StatusSeeOther)
}
