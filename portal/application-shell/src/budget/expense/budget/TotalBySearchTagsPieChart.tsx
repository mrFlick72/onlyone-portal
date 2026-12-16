import React from "react"
import { Box, darken, lighten, useMediaQuery, useTheme } from "@mui/material"
import { PieChart } from "@mui/x-charts/PieChart"
import { TotalDetail } from "../domain/BudgetExpense"
import { TotalBySearchTagsPieChartMessageBundle } from "../../../messages/MessageBundles"

type TotalBySearchTagsPieChartProps = {
    totals: TotalDetail[]
    messages: TotalBySearchTagsPieChartMessageBundle
}

const CHART_HEIGHT = 360

// Ordered so that neighbouring slices stay distinguishable with colour vision deficiencies.
const BASE_COLORS = ["#257de0", "#f47230", "#00b894", "#f2a600", "#ee7fac", "#008a17", "#6a4ce2", "#ec4647"]
// Every tag gets its own slice, so past the base hues the same order is reused in darker and lighter shades.
const SLICE_COLORS = [
    ...BASE_COLORS,
    ...BASE_COLORS.map((color) => darken(color, 0.4)),
    ...BASE_COLORS.map((color) => lighten(color, 0.5)),
]

const TotalBySearchTagsPieChart: React.FC<TotalBySearchTagsPieChartProps> = ({ totals, messages }) => {
    const theme = useTheme()
    const isNarrow = useMediaQuery(theme.breakpoints.down("sm"))

    // The API returns the totals in no particular order.
    const slices = [...totals]
        .sort((a, b) => Number(b.total) - Number(a.total) || a.searchTagValue.localeCompare(b.searchTagValue))
        .map((total, index) => ({
            id: total.searchTagKey,
            value: Number(total.total),
            label: (location: "tooltip" | "legend" | "arc") =>
                location === "legend" ? `${total.searchTagValue}: ${total.total}` : total.searchTagValue,
            color: SLICE_COLORS[index % SLICE_COLORS.length],
        }))

    return <Box sx={{ maxWidth: 720, mx: "auto", py: 2 }}>
        <PieChart
            series={[{
                data: slices,
                valueFormatter: ({ value }) => value.toFixed(2),
                highlightScope: { highlight: "item", fade: "global" },
            }]}
            height={CHART_HEIGHT}
            margin={10}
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
    </Box>
}

export default TotalBySearchTagsPieChart
