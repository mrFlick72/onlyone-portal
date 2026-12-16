import React from "react"
import { IconButton, TableCell, TableRow, Tooltip } from "@mui/material";
import { Add } from "@mui/icons-material";

type DailyBudgetExpenseHeaderProps = {
    key: string,
    date: string,
    total: string,
    totalLabel: string,
    addExpenseLabel: string,
    openNewBudgetExpensePopUp: (date: string) => void
}

const DailyBudgetExpenseHeader: React.FC<DailyBudgetExpenseHeaderProps> = ({ key, date, total, totalLabel, addExpenseLabel, openNewBudgetExpensePopUp }) => {
    return (
        <TableRow key={key} sx={{ '&:last-child td, &:last-child th': { border: 0 } }}>
            <TableCell>{date}</TableCell>
            <TableCell></TableCell>
            <TableCell></TableCell>
            <TableCell></TableCell>
            <TableCell>{totalLabel} {total}</TableCell>
            <TableCell>
                <Tooltip title={addExpenseLabel}>
                    <IconButton size="small" aria-label={addExpenseLabel} onClick={() => openNewBudgetExpensePopUp(date)}>
                        <Add fontSize="small" />
                    </IconButton>
                </Tooltip>
            </TableCell>
        </TableRow>)
}

export default DailyBudgetExpenseHeader 