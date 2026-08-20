package thermal

func (h *ThermalWindowHistory) Latest() (int, bool) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	if len(h.values) == 0 {
		return 0, false
	}
	return h.values[len(h.values)-1], true
}
func (h *ThermalWindowHistory) Count() int { h.mu.RLock(); defer h.mu.RUnlock(); return len(h.values) }

func ExportThermalWindow(history *ThermalWindowHistory) []int {
	values := history.Values()
	out := make([]int, len(values))
	copy(out, values)
	return out
}
