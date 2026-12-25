import { getPdfUtilsApiBaseUrl } from "../../../config/ConfigLoader";

// Ghostscript -dPDFSETTINGS presets understood by pdf-utils, smallest output first.
export type CompressionLevel = "screen" | "ebook" | "printer" | "prepress"

export type MergeResult = {
    blob: Blob
    filename: string
}

// mergePdfs uploads the files in array order (the server merges in that order)
// and returns the merged, compressed PDF.
export async function mergePdfs(files: File[], level: CompressionLevel): Promise<MergeResult> {
    const baseUrl = await getPdfUtilsApiBaseUrl()
    const form = new FormData()
    for (const file of files) {
        form.append("files", file)
    }

    const response = await fetch(`${baseUrl}/api/merge?level=${encodeURIComponent(level)}`, {
        method: "POST",
        credentials: "include",
        headers: {
            Authorization: `Bearer ${window.sessionStorage.getItem("ACCESS_TOKEN")}`,
        },
        body: form,
    })

    if (!response.ok) {
        const message = (await response.text()).trim()
        throw new Error(message || `Request failed with status ${response.status}`)
    }

    return { blob: await response.blob(), filename: "merged.pdf" }
}

export function downloadBlob({ blob, filename }: MergeResult): void {
    const objectUrl = window.URL.createObjectURL(blob)
    const anchor = document.createElement("a")
    anchor.href = objectUrl
    anchor.download = filename
    document.body.appendChild(anchor)
    anchor.click()
    anchor.remove()
    window.URL.revokeObjectURL(objectUrl)
}
