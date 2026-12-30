import {
  Archive,
  Binary,
  BookOpen,
  Braces,
  File,
  FileText,
  FileType2,
  Image as ImageIcon,
  Music,
  PenTool,
  Video,
} from "lucide-react";
import { categoryAccent, formatCategory } from "@/lib/format";
import { cn } from "@/lib/utils";

const sizes = {
  xs: "size-7 rounded-lg [&_svg]:size-3.5",
  sm: "size-8 rounded-lg [&_svg]:size-4",
  md: "size-9 rounded-xl [&_svg]:size-[18px]",
  lg: "size-11 rounded-xl [&_svg]:size-5",
  xl: "size-14 rounded-2xl [&_svg]:size-6",
};

function CategoryIcon({ category }: { category: string }) {
  switch (category) {
    case "Images":
      return <ImageIcon strokeWidth={1.75} />;
    case "Data/Config":
      return <Braces strokeWidth={1.75} />;
    case "Office (OOXML)":
    case "Office (ODF)":
      return <FileType2 strokeWidth={1.75} />;
    case "Ebooks":
      return <BookOpen strokeWidth={1.75} />;
    case "Vector":
      return <PenTool strokeWidth={1.75} />;
    case "Archives":
      return <Archive strokeWidth={1.75} />;
    case "Audio":
      return <Music strokeWidth={1.75} />;
    case "Video":
      return <Video strokeWidth={1.75} />;
    case "Raw/Other":
      return <Binary strokeWidth={1.75} />;
    case "Documents":
    case "Text/Markup":
      return <FileText strokeWidth={1.75} />;
    default:
      return <File strokeWidth={1.75} />;
  }
}

export function FormatGlyph({
  ext,
  category,
  size = "md",
  className,
}: {
  ext: string;
  category?: string;
  size?: keyof typeof sizes;
  className?: string;
}) {
  const resolvedCategory = category ?? formatCategory(ext);

  return (
    <span
      className={cn(
        "flex shrink-0 items-center justify-center border border-white/10 bg-gradient-to-br shadow-inner",
        categoryAccent(resolvedCategory),
        sizes[size],
        className,
      )}
      aria-hidden
    >
      <CategoryIcon category={resolvedCategory} />
    </span>
  );
}
