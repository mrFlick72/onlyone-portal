import React from "react"
import { IconButton, List, ListItem, ListItemText, Paper, Typography } from "@mui/material"
import { ArrowDownward, ArrowUpward, Delete } from "@mui/icons-material"

type PdfFileListProps = {
    files: File[]
    onRemove: (index: number) => void
    onMove: (index: number, direction: -1 | 1) => void
    messages: { moveUp: string, moveDown: string, remove: string }
}

function formatSize(bytes: number): string {
    if (bytes < 1024) return `${bytes} B`
    if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
    return `${(bytes / (1024 * 1024)).toFixed(1)} MB`
}

// PdfFileList renders the queued PDFs in merge order, with controls to reorder
// or remove each one. Order matters: it is the order they are merged in.
const PdfFileList: React.FC<PdfFileListProps> = ({ files, onRemove, onMove, messages }) => {
    if (files.length === 0) return null

    return (
        <Paper variant="outlined">
            <List dense disablePadding>
                {files.map((file, index) => (
                    <ListItem
                        key={`${file.name}-${file.size}-${file.lastModified}-${index}`}
                        divider={index < files.length - 1}
                        secondaryAction={<>
                            <IconButton aria-label={messages.moveUp} disabled={index === 0}
                                onClick={() => onMove(index, -1)}>
                                <ArrowUpward fontSize="small" />
                            </IconButton>
                            <IconButton aria-label={messages.moveDown} disabled={index === files.length - 1}
                                onClick={() => onMove(index, 1)}>
                                <ArrowDownward fontSize="small" />
                            </IconButton>
                            <IconButton aria-label={messages.remove} color="error" onClick={() => onRemove(index)}>
                                <Delete fontSize="small" />
                            </IconButton>
                        </>}>
                        <Typography variant="body2" color="text.secondary" sx={{ width: 28, flexShrink: 0 }}>
                            {index + 1}
                        </Typography>
                        <ListItemText
                            primary={file.name}
                            secondary={formatSize(file.size)}
                            slotProps={{ primary: { noWrap: true } }}
                            sx={{ pr: 16 }} />
                    </ListItem>
                ))}
            </List>
        </Paper>
    )
}

export default PdfFileList
