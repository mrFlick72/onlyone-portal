import React, { useState } from "react"
import { Alert, Box, Button, CircularProgress, Container, Paper, ThemeProvider, Typography } from "@mui/material"
import { MergeType } from "@mui/icons-material"
import themeProvider from "../../theme/ThemeProvider"
import Menu from "../../components/menu/Menu"
import FormSelect, { SelectOption } from "../../components/form/FormSelect"
import { OnlyonePortalPagesConfigMap } from "../../messages/OnlyonePortalPagesConfigMap"
import { MessageBundle } from "../../messages/MessageRepository"
import PdfDropZone from "./PdfDropZone"
import PdfFileList from "./PdfFileList"
import { CompressionLevel, downloadBlob, mergePdfs } from "./domain/PdfRepository"

type PdfJoinerPageProps = {
    messageRegistry: MessageBundle
}

const LEVELS: CompressionLevel[] = ["screen", "ebook", "printer", "prepress"]

const PdfJoinerPage: React.FC<PdfJoinerPageProps> = ({ messageRegistry }) => {
    const configMap = new OnlyonePortalPagesConfigMap()
    const messages = configMap.utilityPdf(messageRegistry)

    const [files, setFiles] = useState<File[]>([])
    const [level, setLevel] = useState<CompressionLevel>("ebook")
    const [busy, setBusy] = useState(false)
    const [error, setError] = useState<string | null>(null)

    const levelOptions: SelectOption[] = LEVELS.map((value) => ({ value, label: messages.compression.levels[value] }))
    const selectedLevel = levelOptions.find((option) => option.value === level)

    const addFiles = (incoming: File[]) => {
        setFiles((prev) => [...prev, ...incoming])
        setError(null)
    }

    const removeFile = (index: number) => {
        setFiles((prev) => prev.filter((_, i) => i !== index))
    }

    const moveFile = (index: number, direction: -1 | 1) => {
        setFiles((prev) => {
            const target = index + direction
            if (target < 0 || target >= prev.length) return prev
            const next = [...prev]
            ;[next[index], next[target]] = [next[target], next[index]]
            return next
        })
    }

    const handleMerge = () => {
        setBusy(true)
        setError(null)
        mergePdfs(files, level)
            .then(downloadBlob)
            .catch((e) => setError(e instanceof Error && e.message ? e.message : messages.error))
            .finally(() => setBusy(false))
    }

    return (
        <ThemeProvider theme={themeProvider}>
            <Paper variant="outlined" sx={{ minHeight: '100vh' }}>
                <Menu messages={messages.menuMessages} navBarItems={[]} />

                <Container maxWidth="md" sx={{ pt: 6, pb: 4 }}>
                    <Paper sx={{ p: 3 }}>
                        <Typography variant="h6">{messages.title}</Typography>
                        <Typography variant="body2" color="text.secondary" sx={{ mb: 3 }}>
                            {messages.description}
                        </Typography>

                        <PdfDropZone onFilesAdded={addFiles} messages={messages.dropZone} />

                        <Box sx={{ mt: 3 }}>
                            <PdfFileList files={files} onRemove={removeFile} onMove={moveFile} messages={messages.fileList} />
                        </Box>

                        {files.length > 0 && <Box sx={{ mt: 3 }}>
                            <FormSelect
                                id="pdfCompressionLevel"
                                label={messages.compression.label}
                                multi={false}
                                options={levelOptions}
                                value={selectedLevel}
                                onChangeHandler={(option: SelectOption | null) =>
                                    option && setLevel(option.value as CompressionLevel)} />

                            <Button
                                fullWidth
                                variant="contained"
                                size="large"
                                sx={{ mt: 2, textTransform: "none" }}
                                disabled={busy}
                                onClick={handleMerge}
                                startIcon={busy ? <CircularProgress size={18} color="inherit" /> : <MergeType />}>
                                {busy ? messages.merging : `${messages.mergeButton} (${files.length})`}
                            </Button>
                        </Box>}

                        {error && <Alert severity="error" sx={{ mt: 3 }}>{error}</Alert>}
                    </Paper>
                </Container>
            </Paper>
        </ThemeProvider>
    )
}

export default PdfJoinerPage
