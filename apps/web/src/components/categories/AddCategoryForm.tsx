import { useForm, type SubmitHandler } from "react-hook-form";
import { Tag } from "lucide-react";
import {
  Dialog,
  DialogPanel,
  Field,
  Fieldset,
  Input,
  Label,
  Legend,
} from "@headlessui/react";
import { clsx } from "cn";
import { mutate } from "swr";
import toast from "react-hot-toast";
import { useState } from "react";
import { CustomButton } from "@/components/CustomButton";
import type { CreateOrUpdateCategoryRequest } from "@/types/category";
import { useCreateCategory } from "@/https/hooks/categories/useCreateCategory";
import { queryKeys } from "@/config/queryKeys";

export default function AddCategoryForm() {
  const [isOpen, setIsOpen] = useState(false);
  const { trigger: addCategory, isMutating: isAddingCategory } =
    useCreateCategory();

  const {
    register,
    handleSubmit,
    reset,
    formState: { errors },
  } = useForm<CreateOrUpdateCategoryRequest>();

  function open() {
    setIsOpen(true);
  }

  function close() {
    setIsOpen(false);
    reset();
  }

  const onSubmit: SubmitHandler<CreateOrUpdateCategoryRequest> = (data) => {
    addCategory(data, {
      onSuccess: (response) => {
        void mutate(queryKeys.categories);
        toast.success(response.message);
        close();
      },
    });
  };

  return (
    <>
      <CustomButton onClick={open} variant="ghost" className="gap-0">
        <Tag height={16} />
        Add Category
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
              className="w-full max-w-md rounded-xl bg-white/5 p-3 backdrop-blur-2xl duration-300 ease-out data-closed:transform-[scale(95%)] data-closed:opacity-0"
            >
              <Fieldset className="space-y-6 p-6">
                <Legend className="text-base/7 font-semibold text-white">
                  Category details
                </Legend>

                <form
                  id="addCategoryForm"
                  onSubmit={handleSubmit(onSubmit)}
                  className="flex flex-col gap-y-1.5"
                >
                  <Field>
                    <Label className="pl-1 text-sm/6 font-medium text-white">
                      Name
                      <span className="text-destructive text-base">*</span>
                    </Label>
                    <Input
                      {...register("name", { required: true })}
                      aria-invalid={!!errors.name}
                      disabled={isAddingCategory}
                      className={clsx(
                        "block w-full rounded-lg border bg-white/5 px-3 py-1.5 text-sm/6 text-white",
                        "focus:not-data-focus:outline-none data-focus:outline-2 data-focus:-outline-offset-2 data-focus:outline-white/25",
                        errors.name
                          ? "border-destructive"
                          : "border-transparent",
                      )}
                    />
                  </Field>
                </form>

                <div className="float-end flex items-center gap-x-2">
                  <CustomButton
                    type="button"
                    variant="secondary"
                    onClick={close}
                    disabled={isAddingCategory}
                  >
                    Cancel
                  </CustomButton>
                  <CustomButton
                    form="addCategoryForm"
                    type="submit"
                    variant="primary"
                    disabled={isAddingCategory}
                  >
                    {isAddingCategory ? "Saving…" : "Save changes"}
                  </CustomButton>
                </div>
              </Fieldset>
            </DialogPanel>
          </div>
        </div>
      </Dialog>
    </>
  );
}
