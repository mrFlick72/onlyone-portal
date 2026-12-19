import React, { useCallback, useEffect, useState } from "react"
import moment, { type Moment } from "moment"
import { Box, Container, Paper, Tab, Tabs, ThemeProvider } from "@mui/material"
import { LocalGroceryStore, Search } from "@mui/icons-material"
import {
    getMonthSearchCriteria,
    getSearchTagsSearchCriteria,
    getYearSearchCriteria,
    setMonthSearchCriteria,
    setSearchTagsSearchCriteria,
    setYearSearchCriteria,
} from "../SearchCriteriaProvider"
import { deleteBudgetExpense, findBudgetExpense, saveBudgetExpense } from "./domain/BudgetExpenseRepository"
import { OnlyonePortalPagesConfigMap } from "../../messages/OnlyonePortalPagesConfigMap"
import { getMonthRegistry } from "../../time/MonthRepository"
import { getSearchTagRegistry } from "../search-tags/domain/SearchTagRepository"
import themeProvider from "../../theme/ThemeProvider"
import SaveBudgetExpensePopUp from "./popup/SaveBudgetExpensePopUp"
import SpentBudgetContent from "./budget/SpentBudgetContent"
import DeleteBudgetExpenseConfirmationPopUp from "./popup/DeleteBudgetExpenseConfirmationPopUp"
import TotalBySearchTags from "./budget/TotalBySearchTags"
import SwitchableDiagram from "../../components/diagram/SwitchableDiagram"
import { toCategoryItems } from "../../components/diagram/Diagram"
import SpentBudgetTotalBanner from "./budget/SpentBudgetTotalBanner"
import SearchBudgetExpensePopUp from "./popup/SearchBudgetExpensePopUp"
import UploadAttachmentPopUp from "../attachment/UploadAttachmentPopUp"
import type { AttachmentTarget } from "../attachment/domain/Attachment"
import Menu from "../../components/menu/Menu"
import OpenPopUpMenuItem from "../../components/menu/OpenPopUpMenuItem"
import SearchTagsPageMenuItem from "../../components/menu/SearchTagsPageMenuItem"
import TabPanel from "../../components/layout/TabPanel"
import { FormDateFormatPattern } from "../../components/form/FormDatePicker"
import type { SelectOption } from "../../components/form/FormSelect"
import type { Month } from "../../time/months"
import type { BudgetExpense, SavedBudgetExpense, SpentBudget } from "./domain/BudgetExpense"
import { MessageBundle } from "../../messages/MessageRepository";

type BudgetExpensePageProps = {
    messageRegistry: MessageBundle
}

const emptySpentBudget: SpentBudget = {
    dailyBudgetExpenseRepresentationList: [],
    totalDetailList: [],
    total: "0.00",
}

const BudgetExpensePage: React.FC<BudgetExpensePageProps> = ({ messageRegistry }) => {
    const configMap = new OnlyonePortalPagesConfigMap()
    const common = configMap.common(messageRegistry)
    const budgetExpenseMessages = configMap.budgetExpense(messageRegistry)

    const [tabPanel, setTabPanel] = useState(0)
    const [id, setId] = useState("")
    const [date, setDate] = useState<Moment>(moment())
    const [amount, setAmount] = useState("0.00")
    const [note, setNote] = useState("")
    const [searchTags, setSearchTags] = useState<SelectOption[]>([])
    const [spentBudget, setSpentBudget] = useState<SpentBudget>(emptySpentBudget)
    const [deletableItem, setDeletableItem] = useState<BudgetExpense | null>(null)
    const [searchTagRegistry, setSearchTagRegistry] = useState<SearchTag[]>([])
    const [monthRegistry, setMonthRegistry] = useState<Month[]>([])

    const [openSaveBudgetExpensePopUp, setOpenSaveBudgetExpensePopUp] = useState(false)
    const [openDeleteBudgetExpensePopUp, setOpenDeleteBudgetExpensePopUp] = useState(false)
    const [openSearchBudgetExpensePopUp, setOpenSearchBudgetExpensePopUp] = useState(false)
    const [openUploadAttachmentPopUp, setOpenUploadAttachmentPopUp] = useState(false)
    const [attachmentTarget, setAttachmentTarget] = useState<AttachmentTarget | null>(null)

    const [selectedMonth, setSelectedMonth] = useState<string>(getMonthSearchCriteria())
    const [selectedYear, setSelectedYear] = useState<string>(getYearSearchCriteria())
    const [selectedSearchTags, setSelectedSearchTags] = useState<SelectOption[]>(
        getSearchTagsSearchCriteria()
            .filter(Boolean)
            .map((value) => ({ value, label: value }))
    )

    const getSpentBudget = useCallback(() => {
        findBudgetExpense({
            month: getMonthSearchCriteria(),
            year: getYearSearchCriteria(),
            searchTagList: getSearchTagsSearchCriteria()
        }).then((data) => {
            setSpentBudget(data)
        })
    }, [])

    const loadCommonData = useCallback(() => {
        getMonthRegistry().then((data) => setMonthRegistry(data))
        getSearchTagRegistry("expense").then((data) => {
            setSearchTagRegistry(data)
            setSelectedSearchTags((currentSelectedSearchTags) =>
                currentSelectedSearchTags.map((selectedTag) => {
                    const foundSearchTag = data.find((item) => item.key === selectedTag.value)
                    return foundSearchTag
                        ? { value: foundSearchTag.key, label: foundSearchTag.value }
                        : selectedTag
                })
            )
        })
    }, [])

    const makeNewBudgetExpensePopUpOpen = useCallback((date: Moment) => {
        setId("")
        setDate(date)
        setAmount("0.00")
        setNote("")
        setSearchTags([])
        setOpenSaveBudgetExpensePopUp(true)
    }, [])

    const makeUpdateBudgetExpensePopUpOpen = useCallback((expense: SavedBudgetExpense) => {
        setId(expense.id ?? "")
        setDate(moment(expense.date, FormDateFormatPattern))
        setAmount(expense.amount.toString())
        setNote(expense.note)
        setSearchTags(expense.searchTags)
        setOpenSaveBudgetExpensePopUp(true)
    }, [])

    const saveBudgetExpensePopUpCloseHandler = useCallback(() => {
        setOpenSaveBudgetExpensePopUp(false)
    }, [])

    const makeDeleteBudgetExpensePopUpOpen = useCallback((dailyBudgetExpense: BudgetExpense) => {
        setOpenDeleteBudgetExpensePopUp(true)
        setDeletableItem(dailyBudgetExpense)
    }, [])

    const deleteBudgetExpensePopUpCloseHandler = useCallback(() => {
        setDeletableItem(null)
        setOpenDeleteBudgetExpensePopUp(false)
    }, [])

    const makeSearchBudgetExpensePopUpOpen = useCallback(() => {
        setOpenSearchBudgetExpensePopUp(true)
    }, [])

    const searchBudgetExpensePopUpCloseHandler = useCallback(() => {
        setOpenSearchBudgetExpensePopUp(false)
    }, [])

    const makeUploadAttachmentPopUpOpen = useCallback((expense: BudgetExpense) => {
        if (!expense.id) {
            return
        }
        setAttachmentTarget({
            budgetId: expense.id,
            budgetType: "expense",
            date: expense.date,
        })
        setOpenUploadAttachmentPopUp(true)
    }, [])

    const uploadAttachmentPopUpCloseHandler = useCallback(() => {
        setOpenUploadAttachmentPopUp(false)
        setAttachmentTarget(null)
    }, [])

    const deleteItem = useCallback(() => {
        if (!deletableItem?.id) {
            return
        }

        deleteBudgetExpense(deletableItem.id).then((response) => {
            if (response.status === 204) {
                getSpentBudget()
                setOpenDeleteBudgetExpensePopUp(false)
            }
        })
    }, [deletableItem, getSpentBudget])

    const savePopupEventHandlers = {
        date: (value: Moment | null) => {
            setDate(value ?? moment())
        },
        amount: (event: React.ChangeEvent<HTMLInputElement>) => {
            setAmount(event.target.value)
        },
        searchTag: (selectedOptions: readonly SelectOption[] | null) => {
            setSearchTags(selectedOptions ? [...selectedOptions] : [])
        },
        note: (event: React.ChangeEvent<HTMLTextAreaElement>) => {
            setNote(event.target.value)
        },
    }

    const searchPopupEventHandlers = {
        searchTag: (selectedOptions: readonly SelectOption[] | null) => {
            setSelectedSearchTags(selectedOptions ? [...selectedOptions] : [])
        },
        month: (selectedOption: SelectOption | null) => {
            setSelectedMonth(selectedOption?.value ?? getMonthSearchCriteria())
        },
        year: (event: React.ChangeEvent<HTMLInputElement>) => {
            setSelectedYear(event.target.value)
        },
    }

    const saveExpense = useCallback(() => {
        saveBudgetExpense({
            id,
            date: date.format(FormDateFormatPattern),
            amount: Number(amount),
            note,
            tags: searchTags.map((tag) => ({ tagKey: tag.value, tagValue: tag.label })),
        }).then((response) => {
            if (response.status === 201 || response.status === 204) {
                getSpentBudget()
                setOpenSaveBudgetExpensePopUp(false)
            }
        })
    }, [amount, date, getSpentBudget, id, note, searchTags])

    useEffect(() => {
        loadCommonData()
        getSpentBudget()
    }, [getSpentBudget, loadCommonData])

    const handleTabPanelChange = (_event: React.SyntheticEvent, newValue: number) => {
        setTabPanel(newValue)
    }

    const navBarItems = [<SpentBudgetTotalBanner key="spent-budget-total" totalLabel={common.totalLabel} total={spentBudget.total} />]

    return (
        <ThemeProvider theme={themeProvider}>
            <Paper variant="outlined" sx={{ display: 'flex', flexDirection: 'column', height: '100vh' }}>
                <SearchBudgetExpensePopUp
                    month={selectedMonth}
                    year={selectedYear}
                    searchTags={selectedSearchTags}
                    monthRegistry={monthRegistry}
                    searchTagRegistry={searchTagRegistry}
                    handlers={searchPopupEventHandlers}
                    modal={configMap.budgetExpense(messageRegistry).searchFilterModal}
                    handleClose={searchBudgetExpensePopUpCloseHandler}
                    open={openSearchBudgetExpensePopUp}
                    saveCallback={() => {
                        setMonthSearchCriteria(selectedMonth)
                        setYearSearchCriteria(selectedYear)
                        setSearchTagsSearchCriteria(selectedSearchTags.map((tag) => tag.value).join(","))
                        setOpenSearchBudgetExpensePopUp(false)
                        getSpentBudget()
                    }}
                />

                <SaveBudgetExpensePopUp
                    open={openSaveBudgetExpensePopUp}
                    handleClose={saveBudgetExpensePopUpCloseHandler}
                    spentBudgetHandlers={savePopupEventHandlers}
                    budgetExpense={{
                        id,
                        date: date.format(FormDateFormatPattern),
                        amount: Number(amount),
                        note,
                        searchTags,
                    }}
                    saveCallback={saveExpense}
                    searchTagRegistry={searchTagRegistry}
                    modal={configMap.budgetExpense(messageRegistry).newBudgetExpenseModal}
                    formMessages={{
                        date: common.form.date,
                        amount: common.form.amount,
                        searchTags: common.form.searchTags,
                        note: common.form.note
                    }}
                />

                <DeleteBudgetExpenseConfirmationPopUp
                    deleteBudgetExpenseAction={deleteItem}
                    open={openDeleteBudgetExpensePopUp}
                    handleClose={deleteBudgetExpensePopUpCloseHandler}
                    modal={configMap.budgetExpense(messageRegistry).deleteModal}
                />

                <UploadAttachmentPopUp
                    open={openUploadAttachmentPopUp}
                    handleClose={uploadAttachmentPopUpCloseHandler}
                    target={attachmentTarget}
                    modal={configMap.budgetExpense(messageRegistry).uploadAttachmentModal}
                />

                <Menu messages={configMap.searchTags(messageRegistry).menuMessages} navBarItems={navBarItems}>
                    <OpenPopUpMenuItem
                        icon={<LocalGroceryStore />}
                        openPopupHandler={() => makeNewBudgetExpensePopUpOpen(moment())}
                        text={configMap.budgetExpense(messageRegistry).menuMessages.insertBudgetModal}
                    />

                    <OpenPopUpMenuItem icon={<Search />} openPopupHandler={makeSearchBudgetExpensePopUpOpen} text={budgetExpenseMessages.menuMessages.searchModal} />

                    <SearchTagsPageMenuItem scope="expense" text={configMap.budgetExpense(messageRegistry).menuMessages.searchTags} />
                </Menu>

                <Container sx={{ flex: 1, display: 'flex', flexDirection: 'column', overflow: 'hidden' }}>
                    <Tabs
                        value={tabPanel}
                        onChange={handleTabPanelChange}
                        textColor="secondary"
                        indicatorColor="secondary"
                        aria-label="secondary tabs example"
                    >
                        <Tab value={0} label={budgetExpenseMessages.tabs.dailyView} />
                        <Tab value={1} label={budgetExpenseMessages.tabs.byTagsView} />
                        <Tab value={2} label={budgetExpenseMessages.tabs.analyticView} />
                    </Tabs>
                    <Box sx={{ flex: 1, overflowY: 'auto', scrollbarWidth: 'none', '&::-webkit-scrollbar': { display: 'none' } }}>
                        <TabPanel value={tabPanel} index={0}>
                            <SpentBudgetContent
                                spentBudget={spentBudget}
                                openNewBudgetExpensePopUp={(date) => makeNewBudgetExpensePopUpOpen(moment(date, FormDateFormatPattern))}
                                openUpdateBudgetExpensePopUp={makeUpdateBudgetExpensePopUpOpen}
                                openDeleteBudgetExpensePopUp={makeDeleteBudgetExpensePopUpOpen}
                                openUploadAttachmentPopUp={makeUploadAttachmentPopUpOpen}
                                messages={{
                                    headers: {
                                        date: common.table.date,
                                        amount: common.table.amount,
                                        note: common.table.note,
                                        type: common.table.type,
                                        details: common.table.details
                                    },
                                    totalLabel: common.totalLabel,
                                    addExpenseLabel: budgetExpenseMessages.menuMessages.insertBudgetModal,
                                    actions: {
                                        edit: common.action.edit,
                                        attach: common.action.attach,
                                        delete: common.action.delete
                                    }
                                }}
                            />
                        </TabPanel>
                        <TabPanel value={tabPanel} index={1}>
                            <TotalBySearchTags
                                totals={spentBudget.totalDetailList || []}
                                messages={{ category: common.table.category, total: common.table.total }} />
                        </TabPanel>
                        <TabPanel value={tabPanel} index={2}>
                            {/* Mounted only when visible: the chart cannot measure itself inside a hidden panel. */}
                            {tabPanel === 2 && <Box sx={{ maxWidth: 720, mx: "auto", py: 2 }}>
                                <SwitchableDiagram
                                    items={toCategoryItems((spentBudget.totalDetailList || []).map((total) => ({
                                        key: total.searchTagKey,
                                        label: total.searchTagValue,
                                        value: Number(total.total),
                                    })))}
                                    messages={budgetExpenseMessages.analyticView}
                                    switchMessages={common.diagram} />
                            </Box>}
                        </TabPanel>
                    </Box>
                </Container>
            </Paper>
        </ThemeProvider>
    )
}

export default BudgetExpensePage
