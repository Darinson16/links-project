import { useGetAllLinks } from "@/https/hooks/links/useGetAllLinks";
import { SquareArrowUpRightEnterIcon } from "lucide-react";
import { useState } from "react";
import AddOrUpdateLinkForm from "./links/AddOrUpdateLinkForm";
import DeleteLinkButton from "./links/DeleteLinkButton";
import CategoryFilterTabs from "./categories/CategoryFilterTabs";

export default function LinksList() {
  const { data: links } = useGetAllLinks();
  const [selectedCategoryId, setSelectedCategoryId] = useState<number | null>(
    null,
  );

  const filteredLinks = links?.data?.filter(
    (link) =>
      selectedCategoryId === null || link.categoryId === selectedCategoryId,
  );

  return (
    <div className="flex flex-col items-center gap-y-3 text-white">
      <CategoryFilterTabs
        selectedCategoryId={selectedCategoryId}
        onSelect={setSelectedCategoryId}
      />

      <section className="flex flex-col items-center gap-y-1.5 text-white transition-colors">
        {links?.data && filteredLinks?.length === 0 && (
          <p className="text-sm/6 text-white/60">
            No links in this category yet.
          </p>
        )}

        {filteredLinks?.map((link) => (
          <div className="group relative flex justify-center" key={link.id}>
            <a
              target="_blank"
              referrerPolicy="no-referrer"
              href={link.linkUrl}
              className="hover:text-muted-foreground flex items-center text-sm/6 font-medium hover:underline"
            >
              {link.name}
              <SquareArrowUpRightEnterIcon height={14} />
            </a>
            <div className="absolute top-1/2 left-full flex -translate-y-1/2 items-center pl-1 opacity-0 transition-opacity duration-150 group-hover:opacity-100 focus-within:opacity-100 [@media(hover:none)]:opacity-100">
              <AddOrUpdateLinkForm link={link} />
              <DeleteLinkButton linkId={link.id} />
            </div>
          </div>
        ))}
      </section>
    </div>
  );
}
