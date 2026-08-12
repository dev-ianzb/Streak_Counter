// category_handlers.go
package main

import (
	"fmt"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type StreakActivityHandler struct {
	repo StreakActivityRepository
}

func (h *StreakActivityHandler) Create(c *fiber.Ctx) error {
	var cat StreakActivity
	if err := c.BodyParser(&cat); err != nil {
		fmt.Println("Error Parsing Streak Activity:", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	id, err := h.repo.Create(&cat)
	if err != nil {
		fmt.Println("Error creating Streak Activity:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	cat.ID = id
	return c.Status(fiber.StatusCreated).JSON(cat)
}

func (h *StreakActivityHandler) GetByID(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	cat, err := h.repo.GetByID(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(cat)
}

func (h *StreakActivityHandler) GetAll(c *fiber.Ctx) error {
	streakActivities, err := h.repo.GetAll()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(streakActivities)
}

func (h *StreakActivityHandler) Update(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	var cat StreakActivity
	if err := c.BodyParser(&cat); err != nil {
		fmt.Println("Error parsing Streak Activity:", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	cat.ID = id
	if err := h.repo.Update(cat); err != nil {
		fmt.Println("Error updating Streak Activity:", err)
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
	}
	return c.SendStatus(fiber.StatusOK)
}

func (h *StreakActivityHandler) Delete(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	if err := h.repo.Delete(id); err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *StreakActivityHandler) Archive(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	var cat StreakActivity

	cat.ID = id
	if err := h.repo.ArchiveStreak(cat); err != nil {
		fmt.Println("Error archiving Streak Activity:", err)
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
	}
	return c.SendStatus(fiber.StatusOK)
}
