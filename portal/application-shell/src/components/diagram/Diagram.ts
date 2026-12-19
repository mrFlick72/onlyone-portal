import { darken, lighten } from "@mui/material"

/** One bar of a histogram or one slice of a pie. */
export type DiagramItem = {
    key: string
    label: string
    value: number
    /** When missing the diagram uses its default colour. */
    color?: string
}

/** Set it to show an error with a retry button in place of the diagram. */
export type DiagramError = {
    message: string
    retryLabel: string
    retryHandler: () => void
}

/** Props shared by every diagram. */
export type DiagramProps = {
    items: DiagramItem[]
    messages: { empty: string }
    height?: number
    loading?: boolean
    error?: DiagramError
}

export const DEFAULT_DIAGRAM_HEIGHT = 360

// Ordered so that neighbouring categories stay distinguishable with colour vision deficiencies.
const BASE_COLORS = ["#257de0", "#f47230", "#00b894", "#f2a600", "#ee7fac", "#008a17", "#6a4ce2", "#ec4647"]
// Every category gets its own colour, so past the base hues the same order is reused in darker and lighter shades.
const CATEGORY_COLORS = [
    ...BASE_COLORS,
    ...BASE_COLORS.map((color) => darken(color, 0.4)),
    ...BASE_COLORS.map((color) => lighten(color, 0.5)),
]

/** Gives each item its own colour, keeping the given order: for ordered data such as years. */
export const withDistinctColors = (items: Omit<DiagramItem, "color">[]): DiagramItem[] =>
    items.map((item, index) => ({ ...item, color: CATEGORY_COLORS[index % CATEGORY_COLORS.length] }))

/**
 * For categories (search tags, not years): biggest first, ties by label, one colour each,
 * so the pie and the histogram show the same category in the same colour.
 */
export const toCategoryItems = (items: Omit<DiagramItem, "color">[]): DiagramItem[] =>
    withDistinctColors([...items].sort((a, b) => b.value - a.value || a.label.localeCompare(b.label)))

export const formatDiagramValue = (value: number | null): string => value === null ? "" : value.toFixed(2)
