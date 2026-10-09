package save

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"sneeder/pkg/player"
)

const MaxSaveSlots = 3

type SaveSlotPreview struct {
	Slot       int
	Exists     bool
	IsCorrupt  bool
	Name       string
	Level      int64
	Silver     int64
	TimePlayed time.Duration
}

type Manager struct {
	SaveDir string
}

func NewManager(saveDir string) *Manager {
	return &Manager{SaveDir: saveDir}
}

func (m *Manager) GetSavePath(slot int) string {
	return filepath.Join(m.SaveDir, fmt.Sprintf("save_slot_%d.json", slot))
}

func (m *Manager) ScanSaveSlots() []SaveSlotPreview {
	previews := make([]SaveSlotPreview, 0, MaxSaveSlots)

	for slot := 1; slot <= MaxSaveSlots; slot++ {
		targetPath := m.GetSavePath(slot)

		data, err := os.ReadFile(targetPath)
		if os.IsNotExist(err) {
			previews = append(previews, SaveSlotPreview{
				Slot:   slot,
				Exists: false,
			})
			continue
		} else if err != nil {
			previews = append(previews, SaveSlotPreview{
				Slot:      slot,
				Exists:    true,
				IsCorrupt: true,
			})
			continue
		}

		// Updated structure to match nested base/stats/resources layout
		var peek struct {
			Base      player.BaseStats     `json:"base"`
			Stats     player.CombatStats   `json:"stats"`
			Resources player.Resources     `json:"resources"`
			Upgrades  player.UpgradeLevels `json:"upgrades"`
			Metadata  struct {
				TimePlayed time.Duration `json:"timePlayed"`
			} `json:"metadata"`
		}

		if err := json.Unmarshal(data, &peek); err != nil {
			previews = append(previews, SaveSlotPreview{
				Slot:      slot,
				Exists:    true,
				IsCorrupt: true,
			})
			continue
		}

		previews = append(previews, SaveSlotPreview{
			Slot:       slot,
			Exists:     true,
			Name:       peek.Base.Name,
			Level:      peek.Stats.Level,
			Silver:     peek.Resources.Silver,
			TimePlayed: peek.Metadata.TimePlayed,
		})
	}

	return previews
}

func (m *Manager) SaveAtomic(slot int, p *player.Player) error {
	saveData := p.SaveData()

	data, err := json.MarshalIndent(saveData, "", "  ")
	if err != nil {
		return fmt.Errorf("json marshalling failed: %w", err)
	}

	targetPath := m.GetSavePath(slot)
	tmpFile := targetPath + ".tmp"
	bakFile := targetPath + ".bak"

	if err := os.WriteFile(tmpFile, data, 0o644); err != nil {
		return fmt.Errorf("failed writing temp save file: %w", err)
	}

	_ = os.Remove(bakFile)

	if _, err := os.Stat(targetPath); err == nil {
		_ = os.Rename(targetPath, bakFile)
	}

	if err := os.Rename(tmpFile, targetPath); err != nil {
		return fmt.Errorf("failed promoting temp save file: %w", err)
	}

	return nil
}

func (m *Manager) LoadFromFile(slot int) (*player.Player, error) {
	targetPath := m.GetSavePath(slot)

	data, err := os.ReadFile(targetPath)
	if err != nil {
		return nil, err
	}

	var saveData player.SaveData
	if err := json.Unmarshal(data, &saveData); err != nil {
		return nil, fmt.Errorf("corrupt save file format: %w", err)
	}

	return player.NewPlayerFromSave(saveData), nil
}

func (m *Manager) DeleteSave(slot int) error {
	targetPath := m.GetSavePath(slot)
	_ = os.Remove(targetPath + ".bak")
	return os.Remove(targetPath)
}
