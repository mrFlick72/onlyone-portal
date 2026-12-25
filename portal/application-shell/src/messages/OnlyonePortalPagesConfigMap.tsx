import { getMessageFor, MessageBundle } from "./MessageRepository";
import {
    AccountPageMessageBundle,
    AnalyticsPageMessageBundle,
    BudgetExpensePageMessageBundle,
    BudgetRevenuePageMessageBundle,
    CommonMessageBundle,
    HomePageMessageBundle,
    MenuMessageBundle,
    PlanDetailPageMessageBundle,
    PlanPageMessageBundle,
    ScheduledExpenseDetailPageMessageBundle,
    ScheduledExpenseListPageMessageBundle,
    SearchTagsPageMessageBundle,
    UtilityPdfPageMessageBundle,
} from "./MessageBundles";

/**
 * Labels shown in the global navigation drawer (rendered by `Menu` ->
 * `GlobalPageNavigation` / `MenuSectionTitle`). They are added to every page's
 * `menuMessages` so the drawer is fully localized regardless of which page is
 * currently mounted.
 */
function globalNavLabels(bundle: MessageBundle) {
    return {
        budgetPageLabel: getMessageFor(bundle, "menu.budgetPage.label"),
        revenuePageLabel: getMessageFor(bundle, "menu.revenuePage.label"),
        scheduledExpensePageLabel: getMessageFor(bundle, "menu.scheduledExpensePage.label"),
        planPageLabel: getMessageFor(bundle, "menu.planPage.label"),
        accountPageLabel: getMessageFor(bundle, "menu.accountPage.label"),
        analyticsPageLabel: getMessageFor(bundle, "menu.analyticsPage.label"),
        utilityPageLabel: getMessageFor(bundle, "menu.utilityPage.label"),
        otherFeatureLabel: getMessageFor(bundle, "menu.otherFeature.label"),
    };
}

function baseMenuMessages(bundle: MessageBundle): MenuMessageBundle {
    return {
        title: getMessageFor(bundle, "menu.title"),
        userProfileLabel: getMessageFor(bundle, "menu.userProfile.label"),
        logOutLabel: getMessageFor(bundle, "menu.logOut.label"),
        ...globalNavLabels(bundle),
    };
}

export class OnlyonePortalPagesConfigMap {

    /**
     * Shared labels reused across pages: table headers, row action buttons,
     * confirmation buttons and form field labels. Pages pull the group they
     * need and pass it down to the relevant leaf component.
     */
    common(bundle: MessageBundle): CommonMessageBundle {
        return {
            table: {
                date: getMessageFor(bundle, "common.table.date"),
                amount: getMessageFor(bundle, "common.table.amount"),
                note: getMessageFor(bundle, "common.table.note"),
                type: getMessageFor(bundle, "common.table.type"),
                details: getMessageFor(bundle, "common.table.details"),
                options: getMessageFor(bundle, "common.table.options"),
                total: getMessageFor(bundle, "common.table.total"),
                category: getMessageFor(bundle, "common.table.category"),
                title: getMessageFor(bundle, "common.table.title"),
                todos: getMessageFor(bundle, "common.table.todos"),
                content: getMessageFor(bundle, "common.table.content"),
                status: getMessageFor(bundle, "common.table.status"),
                description: getMessageFor(bundle, "common.table.description"),
                operation: getMessageFor(bundle, "common.table.operation"),
            },
            action: {
                edit: getMessageFor(bundle, "common.action.edit"),
                delete: getMessageFor(bundle, "common.action.delete"),
                attach: getMessageFor(bundle, "common.action.attach"),
                open: getMessageFor(bundle, "common.action.open"),
                changeStatus: getMessageFor(bundle, "common.action.changeStatus"),
            },
            confirm: {
                yesLabel: getMessageFor(bundle, "common.confirm.yesLabel"),
                noLabel: getMessageFor(bundle, "common.confirm.noLabel"),
            },
            form: {
                date: getMessageFor(bundle, "common.form.date"),
                amount: getMessageFor(bundle, "common.form.amount"),
                note: getMessageFor(bundle, "common.form.note"),
                searchTags: getMessageFor(bundle, "common.form.searchTags"),
                title: getMessageFor(bundle, "common.form.title"),
                content: getMessageFor(bundle, "common.form.content"),
            },
            totalLabel: getMessageFor(bundle, "common.total.label"),
            nav: {
                budget: getMessageFor(bundle, "common.nav.budget"),
                revenue: getMessageFor(bundle, "common.nav.revenue"),
                plans: getMessageFor(bundle, "common.nav.plans"),
                account: getMessageFor(bundle, "common.nav.account"),
            },
            diagram: {
                type: getMessageFor(bundle, "common.diagram.type"),
                pie: getMessageFor(bundle, "common.diagram.pie"),
                histogram: getMessageFor(bundle, "common.diagram.histogram"),
                orientation: getMessageFor(bundle, "common.diagram.orientation"),
                horizontal: getMessageFor(bundle, "common.diagram.horizontal"),
                vertical: getMessageFor(bundle, "common.diagram.vertical"),
            },
        }
    }

    home(bundle: MessageBundle): HomePageMessageBundle {
        return {
            menuMessages: baseMenuMessages(bundle),
            homePage: {
                homeMenuContent: {
                    account: {
                        titleText: getMessageFor(bundle, "homePage.homeMenuContent.account.titleText"),
                        body: getMessageFor(bundle, "homePage.homeMenuContent.account.body"),
                    },
                    budget: {
                        titleText: getMessageFor(bundle, "homePage.homeMenuContent.budget.titleText"),
                        body: getMessageFor(bundle, "homePage.homeMenuContent.budget.body"),
                    },
                    revenue: {
                        titleText: getMessageFor(bundle, "homePage.homeMenuContent.revenue.titleText"),
                        body: getMessageFor(bundle, "homePage.homeMenuContent.revenue.body"),
                    },
                    plan: {
                        titleText: getMessageFor(bundle, "homePage.homeMenuContent.plan.titleText"),
                        body: getMessageFor(bundle, "homePage.homeMenuContent.plan.body"),
                    },
                    analytics: {
                        titleText: getMessageFor(bundle, "homePage.homeMenuContent.analytics.titleText"),
                        body: getMessageFor(bundle, "homePage.homeMenuContent.analytics.body"),
                    },
                    utility: {
                        titleText: getMessageFor(bundle, "homePage.homeMenuContent.utility.titleText"),
                        body: getMessageFor(bundle, "homePage.homeMenuContent.utility.body"),
                    }
                }
            }
        }
    }

    budgetExpense(bundle: MessageBundle): BudgetExpensePageMessageBundle {
        return {
            menuMessages: {
                ...baseMenuMessages(bundle),
                insertBudgetModal: getMessageFor(bundle, "budgetExpensePage.menu.newBudgetExpense"),
                searchModal: getMessageFor(bundle, "budgetExpensePage.menu.search"),
                diagrams: getMessageFor(bundle, "budgetExpensePage.menu.diagrams"),
                searchTags: getMessageFor(bundle, "budgetExpensePage.menu.searchTags"),
            },
            cards: {
                dailyDetails: getMessageFor(bundle, "budgetExpensePage.cards.dailyDetails"),
                totalByCategories: getMessageFor(bundle, "budgetExpensePage.cards.totalByCategories")
            },

            tabs: {
                dailyView: getMessageFor(bundle, "budgetExpensePage.tabs.dailyView"),
                byTagsView: getMessageFor(bundle, "budgetExpensePage.tabs.byTagsView"),
                analyticView: getMessageFor(bundle, "budgetExpensePage.tabs.analyticView")
            },

            analyticView: {
                empty: getMessageFor(bundle, "budgetExpensePage.analyticView.empty")
            },

            newBudgetExpenseModal: {
                id: "insertBudgetModal",
                title: getMessageFor(bundle, "budgetExpensePage.newBudgetExpense.popup.title"),
                closeButtonLabel: getMessageFor(bundle, "common.button.close.label"),
                saveButtonLabel: getMessageFor(bundle, "common.button.save.label")
            },

            searchFilterModal: {
                id: "searchByTagsModal",
                title: getMessageFor(bundle, "budgetExpensePage.search.popup.title"),
                closeButtonLabel: getMessageFor(bundle, "common.button.close.label"),
                saveButtonLabel: getMessageFor(bundle, "common.button.save.label")
            },

            deleteModal: {
                id: "deleteModal",
                title: getMessageFor(bundle, "budgetExpensePage.delete.popup.title"),
                message: getMessageFor(bundle, "budgetExpensePage.delete.popup.message"),
                yesLabel: getMessageFor(bundle, "common.confirm.yesLabel"),
                noLabel: getMessageFor(bundle, "common.confirm.noLabel")
            },

            uploadAttachmentModal: {
                id: "uploadAttachmentModal",
                title: getMessageFor(bundle, "budgetExpensePage.attachment.popup.title"),
                uploadButtonLabel: getMessageFor(bundle, "common.button.upload.label"),
                closeButtonLabel: getMessageFor(bundle, "common.button.close.label"),
                chooseFileLabel: getMessageFor(bundle, "attachment.popup.chooseFile.label"),
                noFileSelectedLabel: getMessageFor(bundle, "attachment.popup.noFileSelected.label"),
                existingAttachmentsLabel: getMessageFor(bundle, "attachment.popup.existingAttachments.label"),
                noAttachmentsLabel: getMessageFor(bundle, "attachment.popup.noAttachments.label"),
                downloadAttachmentLabel: getMessageFor(bundle, "attachment.popup.download.label"),
                deleteAttachmentLabel: getMessageFor(bundle, "attachment.popup.delete.label")
            }
        }
    }

    budgetRevenue(bundle: MessageBundle): BudgetRevenuePageMessageBundle {
        return {
            menuMessages: {
                ...baseMenuMessages(bundle),
                newBudgetRevenue: getMessageFor(bundle, "budgetRevenuePage.menu.newBudgetRevenue"),
                changeYearModal: getMessageFor(bundle, "budgetRevenuePage.menu.changeYear"),
                searchTags: getMessageFor(bundle, "budgetRevenuePage.menu.searchTags")
            },
            deleteModal: {
                id: "deleteBudgetRevenueModal",
                title: getMessageFor(bundle, "budgetRevenuePage.delete.popup.title"),
                message: getMessageFor(bundle, "budgetRevenuePage.delete.popup.message"),
                yesLabel: getMessageFor(bundle, "common.confirm.yesLabel"),
                noLabel: getMessageFor(bundle, "common.confirm.noLabel")
            },
            saveBudgetRevenueModal: {
                id: "saveBudgetRevenueModal",
                title: getMessageFor(bundle, "budgetRevenuePage.newBudgetRevenueModal.title"),
                closeButtonLabel: getMessageFor(bundle, "common.button.close.label"),
                saveButtonLabel: getMessageFor(bundle, "common.button.save.label")
            },
            changeYearModal: {
                id: "changeRevenueYearModal",
                title: getMessageFor(bundle, "budgetRevenuePage.changeYear.popup.title"),
                closeButtonLabel: getMessageFor(bundle, "common.button.close.label"),
                saveButtonLabel: getMessageFor(bundle, "common.button.save.label")
            },
            uploadAttachmentModal: {
                id: "uploadAttachmentModal",
                title: getMessageFor(bundle, "budgetRevenuePage.attachment.popup.title"),
                uploadButtonLabel: getMessageFor(bundle, "common.button.upload.label"),
                closeButtonLabel: getMessageFor(bundle, "common.button.close.label"),
                chooseFileLabel: getMessageFor(bundle, "attachment.popup.chooseFile.label"),
                noFileSelectedLabel: getMessageFor(bundle, "attachment.popup.noFileSelected.label"),
                existingAttachmentsLabel: getMessageFor(bundle, "attachment.popup.existingAttachments.label"),
                noAttachmentsLabel: getMessageFor(bundle, "attachment.popup.noAttachments.label"),
                downloadAttachmentLabel: getMessageFor(bundle, "attachment.popup.download.label"),
                deleteAttachmentLabel: getMessageFor(bundle, "attachment.popup.delete.label")
            }
        }
    }

    searchTags(bundle: MessageBundle): SearchTagsPageMessageBundle {
        return {
            menuMessages: baseMenuMessages(bundle),
            heading: getMessageFor(bundle, "searchTagsPage.heading"),
            tabs: {
                expense: getMessageFor(bundle, "searchTagsPage.tabs.expense"),
                revenue: getMessageFor(bundle, "searchTagsPage.tabs.revenue")
            },
            form: {
                valueLabel: getMessageFor(bundle, "searchTagsPage.form.value.label"),
                saveLabel: getMessageFor(bundle, "searchTagsPage.form.save.label")
            },
            editSearchTagModal: {
                id: "editSearchTagModal",
                title: getMessageFor(bundle, "searchTagsPage.editTag.popup.title"),
                closeButtonLabel: getMessageFor(bundle, "common.button.close.label"),
                saveButtonLabel: getMessageFor(bundle, "common.button.save.label")
            },
            deleteSearchTagModal: {
                id: "deleteSearchTagModal",
                title: getMessageFor(bundle, "searchTagsPage.deleteTag.popup.title"),
                message: getMessageFor(bundle, "searchTagsPage.deleteTag.popup.message"),
                yesLabel: getMessageFor(bundle, "common.confirm.yesLabel"),
                noLabel: getMessageFor(bundle, "common.confirm.noLabel")
            }
        }
    }

    plan(bundle: MessageBundle): PlanPageMessageBundle {
        return {
            menuMessages: {
                ...baseMenuMessages(bundle),
                newPlan: getMessageFor(bundle, "planPage.menu.newPlan"),
            },
            savePlanModal: {
                id: "savePlanModal",
                title: getMessageFor(bundle, "planPage.savePlan.popup.title"),
                closeButtonLabel: getMessageFor(bundle, "common.button.close.label"),
                saveButtonLabel: getMessageFor(bundle, "common.button.save.label")
            },
            deletePlanModal: {
                id: "deletePlanModal",
                title: getMessageFor(bundle, "planPage.deletePlan.popup.title"),
                message: getMessageFor(bundle, "planPage.deletePlan.popup.message"),
                yesLabel: getMessageFor(bundle, "common.confirm.yesLabel"),
                noLabel: getMessageFor(bundle, "common.confirm.noLabel")
            }
        }
    }

    scheduledExpense(bundle: MessageBundle): ScheduledExpenseListPageMessageBundle {
        return {
            menuMessages: {
                ...baseMenuMessages(bundle),
                newScheduledExpense: getMessageFor(bundle, "scheduledExpensePage.menu.newScheduledExpense"),
            },
            heading: getMessageFor(bundle, "scheduledExpensePage.heading"),
            deleteModal: {
                title: getMessageFor(bundle, "scheduledExpensePage.delete.popup.title"),
                message: getMessageFor(bundle, "scheduledExpensePage.delete.popup.message"),
                yesLabel: getMessageFor(bundle, "common.confirm.yesLabel"),
                noLabel: getMessageFor(bundle, "common.confirm.noLabel")
            },
            feedback: {
                deleteError: getMessageFor(bundle, "scheduledExpensePage.feedback.deleteError"),
                statusError: getMessageFor(bundle, "scheduledExpensePage.feedback.statusError"),
            },
            content: {
                headers: {
                    description: getMessageFor(bundle, "common.table.description"),
                    day: getMessageFor(bundle, "scheduledExpensePage.table.day"),
                    month: getMessageFor(bundle, "scheduledExpensePage.table.month"),
                    amount: getMessageFor(bundle, "common.table.amount"),
                    status: getMessageFor(bundle, "common.table.status"),
                    options: getMessageFor(bundle, "common.table.options"),
                },
                monthlyLabel: getMessageFor(bundle, "scheduledExpensePage.table.monthly"),
                actions: {
                    open: getMessageFor(bundle, "common.action.open"),
                    delete: getMessageFor(bundle, "common.action.delete"),
                    pause: getMessageFor(bundle, "scheduledExpensePage.action.pause"),
                    resume: getMessageFor(bundle, "scheduledExpensePage.action.resume"),
                },
                status: {
                    ACTIVE: getMessageFor(bundle, "scheduledExpensePage.status.active"),
                    PAUSED: getMessageFor(bundle, "scheduledExpensePage.status.paused"),
                },
            },
        }
    }

    scheduledExpenseDetail(bundle: MessageBundle): ScheduledExpenseDetailPageMessageBundle {
        return {
            menuMessages: {
                ...baseMenuMessages(bundle),
                backToList: getMessageFor(bundle, "scheduledExpenseDetailPage.menu.backToList"),
            },
            heading: getMessageFor(bundle, "scheduledExpenseDetailPage.heading"),
            headingEdit: getMessageFor(bundle, "scheduledExpenseDetailPage.headingEdit"),
            form: {
                description: getMessageFor(bundle, "scheduledExpenseDetailPage.form.description"),
                amount: getMessageFor(bundle, "common.form.amount"),
                note: getMessageFor(bundle, "common.form.note"),
                searchTags: getMessageFor(bundle, "common.form.searchTags"),
                day: getMessageFor(bundle, "scheduledExpenseDetailPage.form.day"),
                month: getMessageFor(bundle, "scheduledExpenseDetailPage.form.month"),
                setEndDate: getMessageFor(bundle, "scheduledExpenseDetailPage.form.setEndDate"),
                endDate: getMessageFor(bundle, "scheduledExpenseDetailPage.form.endDate"),
            },
            saveButtonLabel: getMessageFor(bundle, "common.button.save.label"),
            backButtonLabel: getMessageFor(bundle, "scheduledExpenseDetailPage.menu.backToList"),
            feedback: {
                success: getMessageFor(bundle, "scheduledExpenseDetailPage.feedback.success"),
                error: getMessageFor(bundle, "scheduledExpenseDetailPage.feedback.error"),
                loadError: getMessageFor(bundle, "scheduledExpenseDetailPage.feedback.loadError"),
            },
        }
    }

    planDetail(bundle: MessageBundle): PlanDetailPageMessageBundle {
        return {
            menuMessages: {
                ...baseMenuMessages(bundle),
                newTodo: getMessageFor(bundle, "planDetailPage.menu.newTodo"),
                backToList: getMessageFor(bundle, "planDetailPage.menu.backToList"),
            },
            statusMessages: {
                TODO: getMessageFor(bundle, "planDetailPage.status.todo"),
                IN_PROGRESS: getMessageFor(bundle, "planDetailPage.status.inProgress"),
                DONE: getMessageFor(bundle, "planDetailPage.status.done"),
                ABORTED: getMessageFor(bundle, "planDetailPage.status.aborted"),
            },
            saveTodoModal: {
                id: "saveTodoModal",
                title: getMessageFor(bundle, "planDetailPage.saveTodo.popup.title"),
                closeButtonLabel: getMessageFor(bundle, "common.button.close.label"),
                saveButtonLabel: getMessageFor(bundle, "common.button.save.label")
            },
            updateTodoModal: {
                id: "updateTodoModal",
                title: getMessageFor(bundle, "planDetailPage.updateTodo.popup.title"),
                closeButtonLabel: getMessageFor(bundle, "common.button.close.label"),
                saveButtonLabel: getMessageFor(bundle, "common.button.save.label")
            },
            deleteTodoModal: {
                id: "deleteTodoModal",
                title: getMessageFor(bundle, "planDetailPage.deleteTodo.popup.title"),
                message: getMessageFor(bundle, "planDetailPage.deleteTodo.popup.message"),
                yesLabel: getMessageFor(bundle, "common.confirm.yesLabel"),
                noLabel: getMessageFor(bundle, "common.confirm.noLabel")
            },
            changeStatusModal: {
                id: "changeStatusModal",
                title: getMessageFor(bundle, "planDetailPage.changeStatus.popup.title"),
                currentLabel: getMessageFor(bundle, "planDetailPage.changeStatus.popup.current"),
                moveToLabel: getMessageFor(bundle, "planDetailPage.changeStatus.popup.moveTo"),
                noTransitionsLabel: getMessageFor(bundle, "planDetailPage.changeStatus.popup.noTransitions"),
                closeButtonLabel: getMessageFor(bundle, "common.button.close.label")
            }
        }
    }

    utilityPdf(bundle: MessageBundle): UtilityPdfPageMessageBundle {
        return {
            menuMessages: baseMenuMessages(bundle),
            title: getMessageFor(bundle, "utilityPdfPage.title"),
            description: getMessageFor(bundle, "utilityPdfPage.description"),
            dropZone: {
                title: getMessageFor(bundle, "utilityPdfPage.dropZone.title"),
                active: getMessageFor(bundle, "utilityPdfPage.dropZone.active"),
                browse: getMessageFor(bundle, "utilityPdfPage.dropZone.browse"),
            },
            fileList: {
                moveUp: getMessageFor(bundle, "utilityPdfPage.fileList.moveUp"),
                moveDown: getMessageFor(bundle, "utilityPdfPage.fileList.moveDown"),
                remove: getMessageFor(bundle, "utilityPdfPage.fileList.remove"),
            },
            compression: {
                label: getMessageFor(bundle, "utilityPdfPage.compression.label"),
                levels: {
                    screen: getMessageFor(bundle, "utilityPdfPage.compression.levels.screen"),
                    ebook: getMessageFor(bundle, "utilityPdfPage.compression.levels.ebook"),
                    printer: getMessageFor(bundle, "utilityPdfPage.compression.levels.printer"),
                    prepress: getMessageFor(bundle, "utilityPdfPage.compression.levels.prepress"),
                },
            },
            mergeButton: getMessageFor(bundle, "utilityPdfPage.mergeButton"),
            merging: getMessageFor(bundle, "utilityPdfPage.merging"),
            error: getMessageFor(bundle, "utilityPdfPage.error"),
        }
    }

    analytics(bundle: MessageBundle): AnalyticsPageMessageBundle {
        return {
            menuMessages: baseMenuMessages(bundle),
            filters: {
                year: getMessageFor(bundle, "analyticsPage.filters.year"),
                month: getMessageFor(bundle, "analyticsPage.filters.month"),
                allMonths: getMessageFor(bundle, "analyticsPage.filters.allMonths"),
                tags: getMessageFor(bundle, "analyticsPage.filters.tags"),
                fromYear: getMessageFor(bundle, "analyticsPage.filters.fromYear"),
                toYear: getMessageFor(bundle, "analyticsPage.filters.toYear"),
                tag: getMessageFor(bundle, "analyticsPage.filters.tag"),
                allTags: getMessageFor(bundle, "analyticsPage.filters.allTags"),
                invalidYearRange: getMessageFor(bundle, "analyticsPage.filters.invalidYearRange"),
            },
            charts: {
                totalByTagTitle: getMessageFor(bundle, "analyticsPage.charts.totalByTag.title"),
                totalByYearTitle: getMessageFor(bundle, "analyticsPage.charts.totalByYear.title"),
            },
            states: {
                empty: getMessageFor(bundle, "analyticsPage.states.empty"),
                error: getMessageFor(bundle, "analyticsPage.states.error"),
                retry: getMessageFor(bundle, "analyticsPage.states.retry"),
            },
            reindex: {
                title: getMessageFor(bundle, "analyticsPage.reindex.title"),
                description: getMessageFor(bundle, "analyticsPage.reindex.description"),
                button: getMessageFor(bundle, "analyticsPage.reindex.button"),
                running: getMessageFor(bundle, "analyticsPage.reindex.running"),
                success: getMessageFor(bundle, "analyticsPage.reindex.success"),
                error: getMessageFor(bundle, "analyticsPage.reindex.error"),
            }
        }
    }

    account(bundle: MessageBundle): AccountPageMessageBundle {
        return {
            menuMessages: baseMenuMessages(bundle),
            form: {
                firstNameLabel: getMessageFor(bundle, "form.firstName.label"),
                lastNameLabel: getMessageFor(bundle, "form.lastName.label"),
                birthDateLabel: getMessageFor(bundle, "form.birthDate.label"),
                emailLabel: getMessageFor(bundle, "form.email.value"),
                phoneLabel: getMessageFor(bundle, "form.phone.value"),
                localeLabel: getMessageFor(bundle, "form.locale.label"),
                localeOptions: [
                    { value: "it", label: getMessageFor(bundle, "form.locale.options.it") },
                    { value: "en", label: getMessageFor(bundle, "form.locale.options.en") },
                ],
                saveButtonLabel: getMessageFor(bundle, "form.save.value"),

            },
            mfaDevices: {
                title: getMessageFor(bundle, "mfaDevices.title"),
                emptyStateLabel: getMessageFor(bundle, "mfaDevices.emptyState.label"),
                methodColumnLabel: getMessageFor(bundle, "mfaDevices.table.method.label"),
                channelColumnLabel: getMessageFor(bundle, "mfaDevices.table.channel.label"),
                defaultColumnLabel: getMessageFor(bundle, "mfaDevices.table.default.label"),
                actionsColumnLabel: getMessageFor(bundle, "mfaDevices.table.actions.label"),
                defaultChipLabel: getMessageFor(bundle, "mfaDevices.table.default.chip"),
                methodEmailLabel: getMessageFor(bundle, "mfaDevices.method.email"),
                methodSmsLabel: getMessageFor(bundle, "mfaDevices.method.sms"),
                deleteActionLabel: getMessageFor(bundle, "mfaDevices.delete.label"),
                deleteDisabledTooltip: getMessageFor(bundle, "mfaDevices.delete.disabledTooltip"),
                addDeviceLabel: getMessageFor(bundle, "mfaDevices.addDevice.label"),
                setDefaultActionLabel: getMessageFor(bundle, "mfaDevices.table.default.setAction"),
            },
            enrollDialog: {
                title: getMessageFor(bundle, "enrollDialog.title"),
                methodStepTitle: getMessageFor(bundle, "enrollDialog.step.method.title"),
                emailMethodLabel: getMessageFor(bundle, "enrollDialog.step.method.emailLabel"),
                smsMethodLabel: getMessageFor(bundle, "enrollDialog.step.method.smsLabel"),
                noMethodsAvailableLabel: getMessageFor(bundle, "enrollDialog.step.method.noMethodsAvailable"),
                nextButtonLabel: getMessageFor(bundle, "enrollDialog.step.method.nextButtonLabel"),
                codeStepTitle: getMessageFor(bundle, "enrollDialog.step.code.title"),
                codeStepDescription: getMessageFor(bundle, "enrollDialog.step.code.description"),
                codeInputLabel: getMessageFor(bundle, "enrollDialog.step.code.inputLabel"),
                confirmButtonLabel: getMessageFor(bundle, "enrollDialog.step.code.confirmButtonLabel"),
                cancelButtonLabel: getMessageFor(bundle, "enrollDialog.cancelButtonLabel"),
                genericErrorMessage: getMessageFor(bundle, "enrollDialog.genericErrorMessage"),
            }
        }
    }
}
