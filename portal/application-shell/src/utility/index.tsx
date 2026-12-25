import React from 'react';

import UtilityApp from "./UtilityApp";
import ComponentInitializer from "../components/ComponentInitializer";
import { authenticationChecker } from "../auth/Authenticator";

authenticationChecker()

ComponentInitializer(<UtilityApp />,)
