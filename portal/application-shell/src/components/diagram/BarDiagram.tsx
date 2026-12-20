import React from "react"
import { Box } from "@mui/material"
import { BarChart } from "@mui/x-charts/BarChart"
import { DEFAULT_DIAGRAM_HEIGHT, DiagramProps, formatDiagramValue } from "./Diagram"
import DiagramErrorAlert from "./DiagramErrorAlert"

export type BarLayout = "vertical" | "horizontal"

type BarDiagramProps = DiagramProps & {
    /** Shown in the legend and the tooltip; no legend when missing. */
    seriesLabel?: string
    /**
     * "horizontal" puts the labels on the left, one per row, so long ones (search tags) never overlap;
     * "vertical" (default) suits only short labels.
     */
    layout?: BarLayout
}

// Room per bar in the horizontal layout, so the chart grows with the number of labels instead of squeezing them.
const HORIZONTAL_ROW_HEIGHT = 32
const HORIZONTAL_AXES_HEIGHT = 80

// The chart is an SVG that exposes no values as text: this list, hidden from sight only, gives screen readers
// (and the e2e suite) every bar as "label: value".
const visuallyHidden = {
    border: 0, clip: "rect(0 0 0 0)", height: "1px", margin: "-1px", overflow: "hidden",
    padding: 0, position: "absolute", whiteSpace: "nowrap", width: "1px",
} as const

const BarDiagram: React.FC<BarDiagramProps> = ({
    items,
    messages,
    height = DEFAULT_DIAGRAM_HEIGHT,
    loading,
    error,
    seriesLabel,
    layout = "vertical",
}) => {
    if (error) {
        return <DiagramErrorAlert error={error} />
    }

    const labels = items.map((item) => item.label)
    // Bars take the item colours only when every item has one, otherwise the series colour.
    const colors = items.every((item) => item.color) ? items.map((item) => item.color as string) : undefined
    const bandAxis = {
        scaleType: "band" as const,
        data: labels,
        ...(colors && { colorMap: { type: "ordinal" as const, values: labels, colors } }),
    }
    const series = [{
        data: items.map((item) => item.value),
        label: seriesLabel,
        valueFormatter: formatDiagramValue,
    }]

    const valueList = <Box component="ul" aria-label={seriesLabel} sx={visuallyHidden}>
        {items.map((item) => <li key={item.key}>{`${item.label}: ${formatDiagramValue(item.value)}`}</li>)}
    </Box>

    if (layout === "horizontal") {
        return <><BarChart
            layout="horizontal"
            // The label column takes the width of the longest label.
            yAxis={[{ ...bandAxis, width: "auto" }]}
            series={series}
            height={Math.max(height, items.length * HORIZONTAL_ROW_HEIGHT + HORIZONTAL_AXES_HEIGHT)}
            loading={loading}
            localeText={{ noData: messages.empty }}
        />{valueList}</>
    }

    return <><BarChart
        xAxis={[bandAxis]}
        series={series}
        height={height}
        loading={loading}
        localeText={{ noData: messages.empty }}
    />{valueList}</>
}

export default BarDiagram
