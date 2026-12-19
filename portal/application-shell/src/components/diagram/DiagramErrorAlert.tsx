import React from "react"
import { Alert, Button } from "@mui/material"
import { DiagramError } from "./Diagram"

const DiagramErrorAlert: React.FC<{ error: DiagramError }> = ({ error }) =>
    <Alert
        severity="error"
        action={<Button color="inherit" size="small" onClick={error.retryHandler}>{error.retryLabel}</Button>}>
        {error.message}
    </Alert>

export default DiagramErrorAlert
