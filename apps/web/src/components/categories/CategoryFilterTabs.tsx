import { Tab, TabGroup, TabList } from "@headlessui/react";
import { ChevronLeftIcon, ChevronRightIcon } from "lucide-react";
import { useCallback, useEffect, useRef, useState } from "react";
import { CustomButton } from "@/components/CustomButton";
import { useGetAllCategories } from "@/https/hooks/categories/useGetAllCategories";

const tabClassName =
  "shrink-0 cursor-pointer snap-start rounded-lg px-3 py-1 text-sm/6 font-medium whitespace-nowrap text-white/70 transition-colors hover:bg-white/5 hover:text-white focus:not-data-focus:outline-none data-focus:outline-2 data-focus:-outline-offset-2 data-focus:outline-white/25 aria-selected:bg-white aria-selected:font-semibold aria-selected:text-black";

export default function CategoryFilterTabs({
  selectedCategoryId,
  onSelect,
}: {
  selectedCategoryId: number | null;
  onSelect: (categoryId: number | null) => void;
}) {
  const { data: categories } = useGetAllCategories();
  const tabListRef = useRef<HTMLDivElement>(null);
  const [canScrollLeft, setCanScrollLeft] = useState(false);
  const [canScrollRight, setCanScrollRight] = useState(false);

  const categoryIndex =
    selectedCategoryId === null
      ? -1
      : (categories?.data?.findIndex(({ id }) => id === selectedCategoryId) ??
        -1);
  const selectedIndex = categoryIndex === -1 ? 0 : categoryIndex + 1;
  const hasOverflow = canScrollLeft || canScrollRight;

  const updateArrows = useCallback(() => {
    const el = tabListRef.current;
    if (!el) return;

    setCanScrollLeft(el.scrollLeft > 0);
    setCanScrollRight(el.scrollLeft + el.clientWidth < el.scrollWidth - 1);
  }, []);

  useEffect(() => {
    const frame = requestAnimationFrame(updateArrows);
    return () => cancelAnimationFrame(frame);
  }, [categories?.data?.length, selectedIndex, updateArrows]);

  useEffect(() => {
    const el = tabListRef.current;
    if (!el) return;

    const observer = new ResizeObserver(updateArrows);
    observer.observe(el);
    return () => observer.disconnect();
  }, [updateArrows]);

  function scrollTabs(direction: -1 | 1) {
    const el = tabListRef.current;
    el?.scrollBy({ left: direction * el.clientWidth, behavior: "smooth" });
  }

  return (
    <div className="flex items-center gap-1">
      {hasOverflow && (
        <CustomButton
          variant="ghost"
          onClick={() => scrollTabs(-1)}
          disabled={!canScrollLeft}
          className="px-1"
          aria-label="Previous categories"
        >
          <ChevronLeftIcon height={16} />
        </CustomButton>
      )}

      <TabGroup
        selectedIndex={selectedIndex}
        onChange={(index) =>
          onSelect(
            index === 0 ? null : (categories?.data?.[index - 1]?.id ?? null),
          )
        }
      >
        <TabList
          ref={tabListRef}
          onScroll={updateArrows}
          className="flex max-w-80 snap-x scrollbar-none items-center gap-1.5 overflow-x-auto scroll-smooth [&::-webkit-scrollbar]:hidden"
        >
          <Tab className={tabClassName}>All</Tab>
          {categories?.data?.map(({ id, name }) => (
            <Tab key={id} className={tabClassName}>
              {name}
            </Tab>
          ))}
        </TabList>
      </TabGroup>

      {hasOverflow && (
        <CustomButton
          variant="ghost"
          onClick={() => scrollTabs(1)}
          disabled={!canScrollRight}
          className="px-1"
          aria-label="Next categories"
        >
          <ChevronRightIcon height={16} />
        </CustomButton>
      )}
    </div>
  );
}
