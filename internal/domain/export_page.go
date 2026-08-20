package domain

const ExportPageSize = 200

func NextExportPage(offset, received int) (int, bool) {
	if received < 0 {
		received = 0
	}
	return offset + received, true
}
