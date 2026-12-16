import { TrashIcon } from "lucide-react";
import { CustomButton } from "../ui/CustomButton";
import { useDeleteLink } from "@/https/hooks/links/useDeleteLink";

export default function DeleteLinkButton({ linkId }: { linkId: number }) {
  const { trigger: deleteLink, isMutating: isDeletingLink } = useDeleteLink();
  return (
    <CustomButton
      variant="ghost"
      onClick={() => deleteLink(linkId)}
      disabled={isDeletingLink}
      className="px-0"
    >
      <TrashIcon className="text-destructive" height={14} />
    </CustomButton>
  );
}
