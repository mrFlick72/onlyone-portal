import React from "react"
import { useMediaQuery, useTheme } from "@mui/material"
import { PieChart } from "@mui/x-charts/PieChart"
import { DEFAULT_DIAGRAM_HEIGHT, DiagramProps, formatDiagramValue } from "./Diagram"
import DiagramErrorAlert from "./DiagramErrorAlert"

const PieDiagram: React.FC<DiagramProps> = ({ items, messages, height = DEFAULT_DIAGRAM_HEIGHT, loading, error }) => {
    const theme = useTheme()
    const isNarrow = useMediaQuery(theme.breakpoints.down("sm"))

    if (error) {
        return <DiagramErrorAlert error={error} />
    }

    const slices = items.map((item) => ({
        id: item.key,
        value: item.value,
        label: (location: "tooltip" | "legend" | "arc") =>
            location === "legend" ? `${item.label}: ${formatDiagramValue(item.value)}` : item.label,
        color: item.color,
    }))

    return <PieChart
        series={[{
            data: slices,
            valueFormatter: ({ value }) => formatDiagramValue(value),
            highlightScope: { highlight: "item", fade: "global" },
        }]}
        height={height}
        margin={10}
        loading={loading}
        slotProps={{
            legend: {
                direction: isNarrow ? "horizontal" : "vertical",
                position: isNarrow
                    ? { vertical: "bottom", horizontal: "center" }
                    : { vertical: slices.length > 10 ? "top" : "middle", horizontal: "end" },
            },
        }}
        localeText={{ noData: messages.empty }}
    />
}

export default PieDiagram
