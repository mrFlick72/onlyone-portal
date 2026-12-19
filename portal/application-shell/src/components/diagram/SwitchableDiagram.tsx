import React, { useState } from "react"
import { Box, ToggleButton, ToggleButtonGroup } from "@mui/material"
import {
    AlignHorizontalLeft as HorizontalBarsIcon,
    AlignVerticalBottom as VerticalBarsIcon,
    BarChart as BarChartIcon,
    PieChart as PieChartIcon,
} from "@mui/icons-material"
import { DiagramSwitchMessageBundle } from "../../messages/MessageBundles"
import { DiagramProps } from "./Diagram"
import PieDiagram from "./PieDiagram"
import BarDiagram, { BarLayout } from "./BarDiagram"

export type DiagramType = "pie" | "histogram"

type SwitchableDiagramProps = DiagramProps & {
    /** The diagrams the user can pick from; the type toggle is hidden when there is only one. Default: both. */
    types?: DiagramType[]
    /** Must be one of types; default: the first of types. */
    defaultType?: DiagramType
    /** Histogram only: the starting orientation, "horizontal" unless set. */
    defaultLayout?: BarLayout
    /** Used by the histogram only. */
    seriesLabel?: string
    switchMessages: DiagramSwitchMessageBundle
}

const ALL_TYPES: DiagramType[] = ["pie", "histogram"]

/**
 * A pie or a histogram of the same items, with a toggle to switch between them,
 * and, while the histogram is shown, a toggle for horizontal or vertical bars.
 */
const SwitchableDiagram: React.FC<SwitchableDiagramProps> = ({
    types = ALL_TYPES,
    defaultType,
    defaultLayout = "horizontal",
    seriesLabel,
    switchMessages,
    ...diagramProps
}) => {
    const [type, setType] = useState<DiagramType>(defaultType ?? types[0])
    const [layout, setLayout] = useState<BarLayout>(defaultLayout)

    return <Box>
        <Box sx={{ display: "flex", flexWrap: "wrap", justifyContent: "flex-end", gap: 1, mb: 1 }}>
            {type === "histogram" &&
                <ToggleButtonGroup
                    value={layout}
                    exclusive
                    size="small"
                    color="secondary"
                    aria-label={switchMessages.orientation}
                    // Clicking the selected button yields null: keep the current orientation.
                    onChange={(_, value: BarLayout | null) => value && setLayout(value)}
                >
                    <ToggleButton value="horizontal" aria-label={switchMessages.horizontal} title={switchMessages.horizontal}>
                        <HorizontalBarsIcon fontSize="small" />
                    </ToggleButton>
                    <ToggleButton value="vertical" aria-label={switchMessages.vertical} title={switchMessages.vertical}>
                        <VerticalBarsIcon fontSize="small" />
                    </ToggleButton>
                </ToggleButtonGroup>}
            {types.length > 1 &&
                <ToggleButtonGroup
                    value={type}
                    exclusive
                    size="small"
                    color="secondary"
                    aria-label={switchMessages.type}
                    // Clicking the selected button yields null: keep the current diagram.
                    onChange={(_, value: DiagramType | null) => value && setType(value)}
                >
                    {types.includes("pie") &&
                        <ToggleButton value="pie" aria-label={switchMessages.pie}>
                            <PieChartIcon fontSize="small" sx={{ mr: 1 }} />{switchMessages.pie}
                        </ToggleButton>}
                    {types.includes("histogram") &&
                        <ToggleButton value="histogram" aria-label={switchMessages.histogram}>
                            <BarChartIcon fontSize="small" sx={{ mr: 1 }} />{switchMessages.histogram}
                        </ToggleButton>}
                </ToggleButtonGroup>}
        </Box>
        {type === "pie"
            ? <PieDiagram {...diagramProps} />
            : <BarDiagram {...diagramProps} seriesLabel={seriesLabel} layout={layout} />}
    </Box>
}

export default SwitchableDiagram
