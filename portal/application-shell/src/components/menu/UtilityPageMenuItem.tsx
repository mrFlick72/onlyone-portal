import React from "react";
import MenuItem from "./MenuItem";
import { Build } from "@mui/icons-material";
import { MenuItemProps } from "./Menu";

const UtilityPageMenuItem: React.FC<MenuItemProps> = ({ text }) => (
    <MenuItem
        icon={<Build />}
        link="/utility/pdf-utils/index"
        text={text} />
);

export default UtilityPageMenuItem
