// Package triage decides how an incoming support ticket should be
// prioritized and which team should own it.
package triage

import (
	"fmt"
	"log"
	"strings"
)

// Ticket is an incoming support request, as the intake form submits it.
type Ticket struct {
	ID                     string
	Subject                string
	Body                   string
	CustomerTier           string // "free", "pro", "enterprise"
	ReportedSeverity       string // "low", "medium", "high", "critical"
	OpenTicketsForCustomer int
}

// Decision is the outcome of triaging a ticket.
type Decision struct {
	Priority string // "P0", "P1", "P2", "P3"
	Team     string // "infra", "billing", "general"
	Reason   string
}

// processedCount and escalatedCount are rough running totals until
// something real is wired up to watch them.
var processedCount int
var escalatedCount int

// TriageTicket decides the priority and owning team for an incoming ticket.
func TriageTicket(t Ticket) (Decision, error) {
	processedCount++
	log.Printf("triage: processing ticket %s (tier=%s severity=%s)", t.ID, t.CustomerTier, t.ReportedSeverity)

	severity := strings.ToLower(strings.TrimSpace(t.ReportedSeverity))
	body := strings.ToLower(t.Body)

	var priority string
	switch severity {
	case "critical":
		priority = "P0"
	case "high":
		priority = "P1"
	case "medium":
		priority = "P2"
	case "low":
		priority = "P3"
	default:
		panic("triage: unknown severity " + t.ReportedSeverity)
	}

	team := "general"
	if strings.Contains(body, "billing") || strings.Contains(body, "invoice") || strings.Contains(body, "charge") {
		team = "billing"
	}
	if strings.Contains(body, "outage") || strings.Contains(body, "down") || strings.Contains(body, "500 error") {
		team = "infra"
		if priority != "P0" {
			priority = "P1"
			log.Printf("triage: bumped ticket %s to P1 for outage keywords", t.ID)
		}
	}

	if t.CustomerTier == "enterprise" {
		if priority == "P2" || priority == "P3" {
			priority = "P1"
		}
		escalatedCount++
		log.Printf("triage: escalated enterprise ticket %s to %s", t.ID, priority)
	}

	if t.OpenTicketsForCustomer >= 5 {
		fmt.Println("trace: customer has", t.OpenTicketsForCustomer, "open tickets on ticket", t.ID, "- flagging for review")
	}

	reason := fmt.Sprintf("severity=%s team=%s tier=%s", severity, team, t.CustomerTier)
	return Decision{Priority: priority, Team: team, Reason: reason}, nil
}
