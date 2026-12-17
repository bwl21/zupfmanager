import { jsPDF } from 'jspdf'
import autoTable from 'jspdf-autotable'
import type { ProjectSongResponse } from '@/types/api'

export function songListPdf(title: string, filters: string, rows: ProjectSongResponse[]) {
  const doc = new jsPDF({ orientation: 'landscape', unit: 'mm', format: 'a4' })
  const width = doc.internal.pageSize.getWidth()
  doc.setFont('helvetica', 'bold').setFontSize(13).text(title, 6, 9)
  doc
    .setFont('helvetica', 'normal')
    .setFontSize(9)
    .text(new Date().toLocaleDateString('de-DE'), width - 6, 9, { align: 'right' })
  const lines: string[] = filters ? doc.splitTextToSize('Filter: ' + filters, width - 12) : []
  if (lines.length) doc.text(lines, 6, 15)
  autoTable(doc, {
    head: [['Title', 'Filename', 'Genre', 'Copyright', 'Diff', 'Prio', 'Comment']],
    body: rows.map((ps) => [
      ps.song?.title || '–',
      ps.song?.filename || '–',
      ps.song?.genre || '–',
      ps.song?.copyright || '–',
      ps.difficulty,
      String(ps.priority),
      ps.comment || '',
    ]),
    startY: 14 + lines.length * 4,
    margin: { top: 8, right: 6, bottom: 13, left: 6 },
    headStyles: {
      fillColor: [220, 220, 220],
      textColor: [0, 0, 0],
      fontStyle: 'bold',
      font: 'helvetica',
      fontSize: 12,
      cellPadding: 0.8,
      lineColor: [180, 180, 180],
      lineWidth: 0.5,
    },
    bodyStyles: {
      font: 'helvetica',
      fontSize: 11,
      cellPadding: 0.6,
      lineColor: [220, 220, 220],
      lineWidth: 0.3,
      textColor: [50, 50, 50],
    },
    alternateRowStyles: {
      fillColor: [250, 250, 250],
    },
    columnStyles: {
      0: { cellWidth: 55 }, // Title
      1: { cellWidth: 75 }, // Filename (wider)
      2: { cellWidth: 30 }, // Genre
      3: { cellWidth: 28 }, // Copyright (narrower)
      4: { cellWidth: 25 }, // Difficulty
      5: { cellWidth: 20 }, // Priority
      6: { cellWidth: 38 }, // Comment (smaller)
    },
  })
  const pages = doc.getNumberOfPages()
  for (let n = 1; n <= pages; n++) {
    doc.setPage(n)
    doc
      .setFontSize(8)
      .setTextColor(100)
      .text(
        'Page ' + n + ' of ' + pages + ' | Total: ' + rows.length + ' songs',
        width / 2,
        doc.internal.pageSize.getHeight() - 6,
        { align: 'center' },
      )
  }
  return doc.output('blob')
}
