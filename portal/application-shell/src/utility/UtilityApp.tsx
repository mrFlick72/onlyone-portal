import React, { useEffect, useMemo, useState } from "react"
import { getAllMessageRegistry } from "../messages/MessageRepository";
import { createBrowserRouter, RouterProvider } from "react-router";
import { isAuthenticated } from "../auth/Authenticator";
import PdfJoinerPage from "./pdf-utils/PdfJoinerPage";

const UtilityApp: React.FC = () => {
    const [messageRegistry, setMessageRegistry] = useState({})

    useEffect(() => {
        isAuthenticated().then()
        setMessageRegistry(getAllMessageRegistry())
    }, []);

    const router = useMemo(() => createBrowserRouter([
        { path: "/utility/pdf-utils/index", element: <PdfJoinerPage messageRegistry={messageRegistry} /> },
    ]), [messageRegistry]);

    return <RouterProvider router={router} />;
}

export default UtilityApp;
