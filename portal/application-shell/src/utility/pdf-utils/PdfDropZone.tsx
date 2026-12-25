import React, { useRef, useState } from "react"
import { Box, Typography } from "@mui/material"
import { UploadFile } from "@mui/icons-material"

type PdfDropZoneProps = {
    onFilesAdded: (files: File[]) => void
    messages: { title: string, active: string, browse: string }
}

function isPdf(file: File): boolean {
    return file.type === "application/pdf" || file.name.toLowerCase().endsWith(".pdf")
}

// PdfDropZone accepts PDFs by drag & drop or by clicking to open the file picker.
const PdfDropZone: React.FC<PdfDropZoneProps> = ({ onFilesAdded, messages }) => {
    const inputRef = useRef<HTMLInputElement>(null)
    const [dragActive, setDragActive] = useState(false)

    const addFiles = (fileList: FileList | null) => {
        const pdfs = Array.from(fileList ?? []).filter(isPdf)
        if (pdfs.length > 0) {
            onFilesAdded(pdfs)
        }
    }

    return (
        <Box
            role="button"
            tabIndex={0}
            onClick={() => inputRef.current?.click()}
            onKeyDown={(event) => {
                if (event.key === "Enter" || event.key === " ") {
                    event.preventDefault()
                    inputRef.current?.click()
                }
            }}
            onDragOver={(event) => {
                event.preventDefault()
                setDragActive(true)
            }}
            onDragLeave={() => setDragActive(false)}
            onDrop={(event) => {
                event.preventDefault()
                setDragActive(false)
                addFiles(event.dataTransfer.files)
            }}
            sx={{
                height: 180,
                display: "flex",
                flexDirection: "column",
                alignItems: "center",
                justifyContent: "center",
                gap: 1,
                cursor: "pointer",
                textAlign: "center",
                border: "2px dashed",
                borderRadius: 2,
                borderColor: dragActive ? "primary.main" : "divider",
                bgcolor: dragActive ? "action.hover" : "background.default",
                transition: "border-color 120ms, background-color 120ms",
                "&:hover": { borderColor: "text.secondary" },
            }}>
            <input
                ref={inputRef}
                type="file"
                accept=".pdf,application/pdf"
                multiple
                hidden
                onChange={(event) => {
                    addFiles(event.target.files)
                    event.target.value = ""
                }} />
            <UploadFile color={dragActive ? "primary" : "action"} fontSize="large" />
            <Typography variant="subtitle1">{dragActive ? messages.active : messages.title}</Typography>
            <Typography variant="body2" color="text.secondary">{messages.browse}</Typography>
        </Box>
    )
}

export default PdfDropZone
