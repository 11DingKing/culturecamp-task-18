package domain

const ExportPageSize = 200

func NextExportPage(offset, received int) (int, bool) {
	if received < 0 {
		received = 0
	}
	next := offset + received
	if received == 0 {
		return next, true
	}
	if received < ExportPageSize {
		return next, true
	}
	return next, false
}
