import { useGetAllLinks } from "@/https/hooks/links/useGetAllLinks";
import { SquareArrowUpRightEnterIcon } from "lucide-react";

export default function LinksList() {
  const { data: links } = useGetAllLinks();
  return (
    <section className="flex flex-col items-center gap-y-1.5 text-white transition-colors">
      {links?.data?.map(({ id, name, linkUrl }) => (
        <a
          key={id}
          target="_blank"
          referrerPolicy="no-referrer"
          href={linkUrl}
          className="hover:text-muted-foreground flex items-center text-sm/6 font-medium hover:underline"
        >
          {name}
          <SquareArrowUpRightEnterIcon height={14} />
        </a>
      ))}
    </section>
  );
}
