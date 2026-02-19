interface DateRangePickerProps {
  startDate: string // YYYY-MM-DD
  endDate: string
  onChange: (start: string, end: string) => void
}

export function DateRangePicker({
  startDate,
  endDate,
  onChange,
}: DateRangePickerProps) {
  return (
    <div className="flex items-center gap-2 text-sm">
      <label className="text-gray-500">Dari</label>
      <input
        type="date"
        value={startDate}
        onChange={(e) => onChange(e.target.value, endDate)}
        className="border rounded px-2 py-1 text-sm text-gray-700 focus:outline-none focus:ring-1 focus:ring-gray-300"
      />
      <label className="text-gray-500">s/d</label>
      <input
        type="date"
        value={endDate}
        min={startDate}
        onChange={(e) => onChange(startDate, e.target.value)}
        className="border rounded px-2 py-1 text-sm text-gray-700 focus:outline-none focus:ring-1 focus:ring-gray-300"
      />
    </div>
  )
}
