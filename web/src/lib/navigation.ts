import {
  History as HistoryIcon,
  LayoutGrid,
  Repeat2,
  Sparkles,
  type LucideIcon,
} from "lucide-react";

export type NavItem = {
  id: string;
  label: string;
  hint: string;
  icon: LucideIcon;
};

export const NAV_ITEMS: NavItem[] = [
  {
    id: "convert",
    label: "Convert",
    hint: "Upload & transform",
    icon: Repeat2,
  },
  {
    id: "formats",
    label: "Formats",
    hint: "Explore conversions",
    icon: LayoutGrid,
  },
  {
    id: "history",
    label: "History",
    hint: "Recent files",
    icon: HistoryIcon,
  },
  {
    id: "about",
    label: "About",
    hint: "How it works",
    icon: Sparkles,
  },
];

export const SECTION_IDS = NAV_ITEMS.map((item) => item.id);
