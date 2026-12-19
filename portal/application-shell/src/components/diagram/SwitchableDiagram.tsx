import React, { useState } from "react"
import { Box, ToggleButton, ToggleButtonGroup } from "@mui/material"
import { BarChart as BarChartIcon, PieChart as PieChartIcon } from "@mui/icons-material"
import { DiagramSwitchMessageBundle } from "../../messages/MessageBundles"
import { DiagramProps } from "./Diagram"
import PieDiagram from "./PieDiagram"
import BarDiagram from "./BarDiagram"

export type DiagramType = "pie" | "histogram"

type SwitchableDiagramProps = DiagramProps & {
    defaultType?: DiagramType
    /** Used by the histogram only. */
    seriesLabel?: string
    switchMessages: DiagramSwitchMessageBundle
}

/** A pie or a histogram of the same items, with a toggle to switch between them. */
const SwitchableDiagram: React.FC<SwitchableDiagramProps> = ({ defaultType = "pie", seriesLabel, switchMessages, ...diagramProps }) => {
    const [type, setType] = useState<DiagramType>(defaultType)

    return <Box>
        <Box sx={{ display: "flex", justifyContent: "flex-end", mb: 1 }}>
            <ToggleButtonGroup
                value={type}
                exclusive
                size="small"
                color="secondary"
                aria-label={switchMessages.type}
                // Clicking the selected button yields null: keep the current diagram.
                onChange={(_, value: DiagramType | null) => value && setType(value)}
            >
                <ToggleButton value="pie" aria-label={switchMessages.pie}>
                    <PieChartIcon fontSize="small" sx={{ mr: 1 }} />{switchMessages.pie}
                </ToggleButton>
                <ToggleButton value="histogram" aria-label={switchMessages.histogram}>
                    <BarChartIcon fontSize="small" sx={{ mr: 1 }} />{switchMessages.histogram}
                </ToggleButton>
            </ToggleButtonGroup>
        </Box>
        {type === "pie"
            ? <PieDiagram {...diagramProps} />
            // Horizontal: the items are categories, whose long labels overlap under vertical bars.
            : <BarDiagram {...diagramProps} seriesLabel={seriesLabel} layout="horizontal" />}
    </Box>
}

export default SwitchableDiagram
