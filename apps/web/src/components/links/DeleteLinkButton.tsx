import { TrashIcon } from "lucide-react";
import { Dialog, DialogPanel, DialogTitle } from "@headlessui/react";
import { mutate } from "swr";
import toast from "react-hot-toast";
import { useState } from "react";
import { CustomButton } from "../CustomButton";
import { useDeleteLink } from "@/https/hooks/links/useDeleteLink";
import { queryKeys } from "@/config/queryKeys";

export default function DeleteLinkButton({ linkId }: { linkId: number }) {
  const [isOpen, setIsOpen] = useState(false);
  const { trigger: deleteLink, isMutating: isDeletingLink } = useDeleteLink();

  function open() {
    setIsOpen(true);
  }

  function close() {
    setIsOpen(false);
  }

  function handleDelete() {
    deleteLink(linkId, {
      onSuccess: (response) => {
        void mutate(queryKeys.links);
        toast.success(response.message);
        close();
      },
    });
  }

  return (
    <>
      <CustomButton
        variant="ghost"
        onClick={open}
        className="px-0"
        aria-label="Delete link"
      >
        <TrashIcon className="text-destructive" height={14} />
      </CustomButton>

      <Dialog
        open={isOpen}
        as="div"
        className="relative z-10 focus:outline-none"
        onClose={close}
      >
        <div className="fixed inset-0 z-10 w-screen overflow-y-auto">
          <div className="flex min-h-full items-center justify-center p-4">
            <DialogPanel
              transition
              className="w-full max-w-sm rounded-xl bg-white/5 p-6 backdrop-blur-2xl duration-300 ease-out data-closed:transform-[scale(95%)] data-closed:opacity-0"
            >
              <div className="space-y-6">
                <DialogTitle className="text-base/7 font-semibold text-white">
                  Delete link
                </DialogTitle>

                <p className="text-sm/6 text-white/70">
                  Are you sure you want to delete this link? This action cannot
                  be undone.
                </p>

                <div className="float-end flex items-center gap-x-2">
                  <CustomButton
                    type="button"
                    variant="secondary"
                    onClick={close}
                    disabled={isDeletingLink}
                  >
                    Cancel
                  </CustomButton>
                  <CustomButton
                    type="button"
                    variant="destructive"
                    onClick={handleDelete}
                    disabled={isDeletingLink}
                  >
                    {isDeletingLink ? "Deleting…" : "Delete"}
                  </CustomButton>
                </div>
              </div>
            </DialogPanel>
          </div>
        </div>
      </Dialog>
    </>
  );
}
