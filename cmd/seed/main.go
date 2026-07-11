package main

import (
	"fmt"
	"log"
	"time"

	"github.com/berkayvuranok/ticketforge/configs"
	"github.com/berkayvuranok/ticketforge/database"
	"github.com/berkayvuranok/ticketforge/internal/entity"
	"github.com/berkayvuranok/ticketforge/pkg/logger"
	"github.com/berkayvuranok/ticketforge/pkg/password"
	"gorm.io/gorm"
)

func main() {
	cfg, err := configs.Load()
	if err != nil {
		log.Fatal(err)
	}

	zlog := logger.MustNew(cfg.App.Env)
	db, err := database.NewPostgres(cfg.Database, cfg.IsDevelopment(), zlog)
	if err != nil {
		log.Fatal(err)
	}

	if err := seed(db); err != nil {
		log.Fatal(err)
	}
	fmt.Println("✓ Demo data seeded successfully")
}

func seed(db *gorm.DB) error {
	var count int64
	db.Model(&entity.Event{}).Where("status = ?", entity.EventStatusPublished).Count(&count)
	if count > 0 {
		fmt.Println("Published events already exist, skipping seed")
		return nil
	}

	hash, _ := password.Hash("Password123!")
	organizer := entity.User{
		Email:         "organizer@ticketforge.com",
		PasswordHash:  hash,
		FirstName:     "Demo",
		LastName:      "Organizer",
		Role:          entity.RoleOrganizer,
		Status:        entity.UserStatusActive,
		EmailVerified: true,
	}
	if err := db.Where("email = ?", organizer.Email).FirstOrCreate(&organizer).Error; err != nil {
		return err
	}

	org := entity.Organization{
		Name:    "TicketForge Events",
		Slug:    "ticketforgeevents",
		OwnerID: organizer.ID,
		Status:  entity.OrgStatusActive,
	}
	desc := "Premier event organizer for concerts, cinema, sports and conferences"
	org.Description = &desc
	if err := db.Where("slug = ?", org.Slug).FirstOrCreate(&org).Error; err != nil {
		return err
	}

	db.Where("organization_id = ? AND user_id = ?", org.ID, organizer.ID).
		FirstOrCreate(&entity.OrganizationMember{
			OrganizationID: org.ID,
			UserID:         organizer.ID,
			Role:           entity.OrgRoleOwner,
			Accepted:       true,
		})

	venues := []entity.Venue{
		{OrganizationID: org.ID, Name: "Zorlu PSM", Capacity: 2500, AddressLine1: "Zorlu Center", City: "Istanbul", Country: "Turkey", PostalCode: "34340", Status: entity.VenueStatusActive},
		{OrganizationID: org.ID, Name: "Cinemaximum Arena", Capacity: 800, AddressLine1: "Kanyon Mall", City: "Istanbul", Country: "Turkey", PostalCode: "34394", Status: entity.VenueStatusActive},
		{OrganizationID: org.ID, Name: "Turk Telekom Stadium", Capacity: 52000, AddressLine1: "Aydınlı Yolu", City: "Istanbul", Country: "Turkey", PostalCode: "34000", Status: entity.VenueStatusActive},
		{OrganizationID: org.ID, Name: "IF Performance Hall", Capacity: 1500, AddressLine1: "Harbiye Mah.", City: "Istanbul", Country: "Turkey", PostalCode: "34367", Status: entity.VenueStatusActive},
	}
	for i := range venues {
		if err := db.Where("name = ? AND organization_id = ?", venues[i].Name, org.ID).
			FirstOrCreate(&venues[i]).Error; err != nil {
			return err
		}
	}

	var categories []entity.Category
	if err := db.Find(&categories).Error; err != nil {
		return err
	}
	if len(categories) == 0 {
		defaultCats := []entity.Category{
			{Name: "Music", Slug: "music", Description: strPtr("Concerts and music festivals")},
			{Name: "Sports", Slug: "sports", Description: strPtr("Sporting events and tournaments")},
			{Name: "Technology", Slug: "technology", Description: strPtr("Tech conferences and meetups")},
			{Name: "Arts", Slug: "arts", Description: strPtr("Art exhibitions and performances")},
			{Name: "Business", Slug: "business", Description: strPtr("Business conferences and networking")},
		}
		for i := range defaultCats {
			if err := db.Where("slug = ?", defaultCats[i].Slug).FirstOrCreate(&defaultCats[i]).Error; err != nil {
				return err
			}
		}
		categories = defaultCats
	}
	catMap := map[string]entity.Category{}
	for _, c := range categories {
		catMap[c.Slug] = c
	}

	now := time.Now()
	events := []struct {
		event   entity.Event
		tickets []entity.TicketType
	}{
		{
			event: entity.Event{
				OrganizationID: org.ID,
				VenueID:        venues[0].ID,
				CategoryID:     ptrUUID(catMap["music"].ID),
				OrganizerID:    organizer.ID,
				Title:          "Coldplay — Music of the Spheres World Tour",
				Slug:           "coldplay-music-of-spheres-istanbul",
				Description:    "Experience Coldplay live at Zorlu PSM. An unforgettable night featuring hits from Music of the Spheres, A Head Full of Dreams, and classics spanning their entire career. Premium sound, stunning visuals, and wristband light show included.",
				Capacity:       2500,
				StartDate:      now.AddDate(0, 2, 15).Truncate(time.Hour).Add(20 * time.Hour),
				EndDate:        now.AddDate(0, 2, 15).Truncate(time.Hour).Add(23 * time.Hour),
				Status:         entity.EventStatusPublished,
				BannerURL:      strPtr("https://images.unsplash.com/photo-1459749411175-04bf5292ceea?w=1200&q=80"),
			},
			tickets: []entity.TicketType{
				{Name: "VIP Package", Kind: entity.TicketTypeVIP, Price: 45000, Quantity: 200, MaxPerOrder: 4, Description: strPtr("Front row + merch bundle")},
				{Name: "Standard", Kind: entity.TicketTypeStandard, Price: 18000, Quantity: 1800, MaxPerOrder: 6},
				{Name: "Early Bird", Kind: entity.TicketTypeEarlyBird, Price: 12000, Quantity: 500, MaxPerOrder: 4},
			},
		},
		{
			event: entity.Event{
				OrganizationID: org.ID,
				VenueID:        venues[1].ID,
				CategoryID:     ptrUUID(catMap["arts"].ID),
				OrganizerID:    organizer.ID,
				Title:          "Dune: Part Three — World Premiere Screening",
				Slug:           "dune-part-three-premiere",
				Description:    "Be among the first to witness the epic conclusion of the Dune saga on the big screen. IMAX format, Dolby Atmos sound, exclusive premiere Q&A with the cast. Limited seats — book early.",
				Capacity:       800,
				StartDate:      now.AddDate(0, 1, 20).Truncate(time.Hour).Add(19 * time.Hour),
				EndDate:        now.AddDate(0, 1, 20).Truncate(time.Hour).Add(22 * time.Hour),
				Status:         entity.EventStatusPublished,
				BannerURL:      strPtr("https://images.unsplash.com/photo-1489599849927-2ee91cede3ba?w=1200&q=80"),
			},
			tickets: []entity.TicketType{
				{Name: "IMAX Premium", Kind: entity.TicketTypeVIP, Price: 35000, Quantity: 100, MaxPerOrder: 4},
				{Name: "Standard Seat", Kind: entity.TicketTypeStandard, Price: 15000, Quantity: 600, MaxPerOrder: 6},
				{Name: "Student", Kind: entity.TicketTypeStudent, Price: 8000, Quantity: 100, MaxPerOrder: 2},
			},
		},
		{
			event: entity.Event{
				OrganizationID: org.ID,
				VenueID:        venues[2].ID,
				CategoryID:     ptrUUID(catMap["sports"].ID),
				OrganizerID:    organizer.ID,
				Title:          "Galatasaray vs Fenerbahce — Turkish Super Lig",
				Slug:           "galatasaray-fenerbahce-derby",
				Description:    "The biggest derby in Turkish football. Galatasaray hosts Fenerbahce at Turk Telekom Stadium. Electric atmosphere guaranteed. All tickets include stadium access and match programme.",
				Capacity:       52000,
				StartDate:      now.AddDate(0, 1, 5).Truncate(time.Hour).Add(20 * time.Hour),
				EndDate:        now.AddDate(0, 1, 5).Truncate(time.Hour).Add(22 * time.Hour),
				Status:         entity.EventStatusPublished,
				BannerURL:      strPtr("https://images.unsplash.com/photo-1574629810360-7efbbe195018?w=1200&q=80"),
			},
			tickets: []entity.TicketType{
				{Name: "VIP Lounge", Kind: entity.TicketTypeVIP, Price: 250000, Quantity: 500, MaxPerOrder: 4},
				{Name: "Tribune A", Kind: entity.TicketTypeStandard, Price: 80000, Quantity: 15000, MaxPerOrder: 6},
				{Name: "General Admission", Kind: entity.TicketTypeStandard, Price: 35000, Quantity: 30000, MaxPerOrder: 8},
				{Name: "Student", Kind: entity.TicketTypeStudent, Price: 15000, Quantity: 2000, MaxPerOrder: 2},
			},
		},
		{
			event: entity.Event{
				OrganizationID: org.ID,
				VenueID:        venues[3].ID,
				CategoryID:     ptrUUID(catMap["technology"].ID),
				OrganizerID:    organizer.ID,
				Title:          "GoConf 2026 — Istanbul Edition",
				Slug:           "goconf-2026-istanbul",
				Description:    "Turkey's largest Go developer conference. 2 days of talks, workshops, and networking with engineers from Google, Uber, and leading startups. Includes lunch, swag bag, and after-party access.",
				Capacity:       1500,
				StartDate:      now.AddDate(0, 3, 10).Truncate(time.Hour).Add(9 * time.Hour),
				EndDate:        now.AddDate(0, 3, 11).Truncate(time.Hour).Add(18 * time.Hour),
				Status:         entity.EventStatusPublished,
				BannerURL:      strPtr("https://images.unsplash.com/photo-1540575467063-178a50c2df87?w=1200&q=80"),
			},
			tickets: []entity.TicketType{
				{Name: "Full Pass", Kind: entity.TicketTypeStandard, Price: 50000, Quantity: 1000, MaxPerOrder: 5},
				{Name: "Early Bird", Kind: entity.TicketTypeEarlyBird, Price: 35000, Quantity: 300, MaxPerOrder: 3},
				{Name: "Student Pass", Kind: entity.TicketTypeStudent, Price: 15000, Quantity: 200, MaxPerOrder: 1},
			},
		},
		{
			event: entity.Event{
				OrganizationID: org.ID,
				VenueID:        venues[0].ID,
				CategoryID:     ptrUUID(catMap["music"].ID),
				OrganizerID:    organizer.ID,
				Title:          "Tarkan — Harbiye Açıkhava Konseri",
				Slug:           "tarkan-harbiye-konseri",
				Description:    "Turkey's biggest pop star returns to the stage. An open-air summer concert featuring new tracks and timeless hits. Special guest performances and fireworks finale.",
				Capacity:       5000,
				StartDate:      now.AddDate(0, 4, 1).Truncate(time.Hour).Add(21 * time.Hour),
				EndDate:        now.AddDate(0, 4, 1).Truncate(time.Hour).Add(24 * time.Hour),
				Status:         entity.EventStatusPublished,
				BannerURL:      strPtr("https://images.unsplash.com/photo-1506157786151-b8491531f063?w=1200&q=80"),
			},
			tickets: []entity.TicketType{
				{Name: "Golden Circle", Kind: entity.TicketTypeVIP, Price: 55000, Quantity: 300, MaxPerOrder: 4},
				{Name: "Standing", Kind: entity.TicketTypeStandard, Price: 22000, Quantity: 3500, MaxPerOrder: 6},
				{Name: "Early Bird", Kind: entity.TicketTypeEarlyBird, Price: 16000, Quantity: 800, MaxPerOrder: 4},
			},
		},
		{
			event: entity.Event{
				OrganizationID: org.ID,
				VenueID:        venues[1].ID,
				CategoryID:     ptrUUID(catMap["arts"].ID),
				OrganizerID:    organizer.ID,
				Title:          "Marvel Marathon — Infinity Saga",
				Slug:           "marvel-infinity-saga-marathon",
				Description:    "All 23 Marvel Cinematic Universe films in chronological order. 48-hour marathon event with intermissions, themed snacks, and exclusive collector poster. True fan experience.",
				Capacity:       400,
				StartDate:      now.AddDate(0, 2, 1).Truncate(time.Hour).Add(10 * time.Hour),
				EndDate:        now.AddDate(0, 2, 3).Truncate(time.Hour).Add(10 * time.Hour),
				Status:         entity.EventStatusPublished,
				BannerURL:      strPtr("https://images.unsplash.com/photo-1536440136628-849c177e76a1?w=1200&q=80"),
			},
			tickets: []entity.TicketType{
				{Name: "Marathon Pass", Kind: entity.TicketTypeVIP, Price: 75000, Quantity: 100, MaxPerOrder: 2, Description: strPtr("VIP lounge access between films")},
				{Name: "Standard Pass", Kind: entity.TicketTypeStandard, Price: 40000, Quantity: 300, MaxPerOrder: 4},
			},
		},
	}

	for _, item := range events {
		e := item.event
		pub := time.Now()
		e.PublishedAt = &pub
		if err := db.Where("slug = ?", e.Slug).FirstOrCreate(&e).Error; err != nil {
			return err
		}
		for _, tt := range item.tickets {
			tt.EventID = e.ID
			tt.IsActive = true
			if tt.MaxPerOrder == 0 {
				tt.MaxPerOrder = 10
			}
			name := tt.Name
			if err := db.Where("event_id = ? AND name = ?", e.ID, name).FirstOrCreate(&tt).Error; err != nil {
				return err
			}
		}
	}

	return nil
}

func strPtr(s string) *string { return &s }

func ptrUUID(id entity.UUID) *entity.UUID { return &id }
