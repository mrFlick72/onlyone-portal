import React from "react"
import { BarChart } from "@mui/x-charts/BarChart"
import { DEFAULT_DIAGRAM_HEIGHT, DiagramProps, formatDiagramValue } from "./Diagram"
import DiagramErrorAlert from "./DiagramErrorAlert"

type BarDiagramProps = DiagramProps & {
    /** Shown in the legend and the tooltip; no legend when missing. */
    seriesLabel?: string
}

const BarDiagram: React.FC<BarDiagramProps> = ({ items, messages, height = DEFAULT_DIAGRAM_HEIGHT, loading, error, seriesLabel }) => {
    if (error) {
        return <DiagramErrorAlert error={error} />
    }

    const labels = items.map((item) => item.label)
    // Bars take the item colours only when every item has one, otherwise the series colour.
    const colors = items.every((item) => item.color) ? items.map((item) => item.color as string) : undefined

    return <BarChart
        xAxis={[{
            scaleType: "band",
            data: labels,
            ...(colors && { colorMap: { type: "ordinal" as const, values: labels, colors } }),
        }]}
        series={[{
            data: items.map((item) => item.value),
            label: seriesLabel,
            valueFormatter: formatDiagramValue,
        }]}
        height={height}
        loading={loading}
        localeText={{ noData: messages.empty }}
    />
}

export default BarDiagram
