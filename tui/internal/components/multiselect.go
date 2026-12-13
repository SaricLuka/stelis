package components

import "charm.land/huh/v2"

// NewIDMultiSelect adds an All row to a list of positive IDs. Only real IDs
// are written to the selection, including when Huh toggles every option.
func NewIDMultiSelect(options []huh.Option[int64], selected *[]int64) *huh.MultiSelect[int64] {
	rows := append([]huh.Option[int64]{huh.NewOption("All", int64(0))}, options...)
	rows[0] = rows[0].Selected(len(*selected) == len(options))
	selection := &idSelection{rows: rows, selected: selected}
	// Keep the entire selection visible to Huh. Filtering creates a separate
	// slice of option copies and would let All select hidden rows.
	return huh.NewMultiSelect[int64]().Filterable(false).Options(rows...).Accessor(selection)
}

type idSelection struct {
	rows     []huh.Option[int64]
	selected *[]int64
}

func (s *idSelection) Get() []int64 { return *s.selected }

func (s *idSelection) Set(ids []int64) {
	// Huh reports checked values in option order and renders the same slice
	// passed to Options. Update it in place so the cursor stays on its row.
	all := len(ids) > 0 && ids[0] == 0
	if all {
		ids = ids[1:]
	}
	items := s.rows[1:]
	wasAll := len(*s.selected) == len(items)
	if all != wasAll {
		ids = nil
		for i, item := range items {
			items[i] = item.Selected(all)
			if all {
				ids = append(ids, item.Value)
			}
		}
	}
	s.rows[0] = s.rows[0].Selected(len(ids) == len(items))
	*s.selected = ids
}
