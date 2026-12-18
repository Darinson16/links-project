import { Controller, useForm, type SubmitHandler } from "react-hook-form";
import { ChevronDownIcon, Link, Pen } from "lucide-react";
import { mutate } from "swr";
import toast from "react-hot-toast";
import { useGetAllCategories } from "@/https/hooks/categories/useGetAllCategories";
import {
  Dialog,
  DialogPanel,
  Field,
  Fieldset,
  Input,
  Label,
  Legend,
  Select,
  Textarea,
} from "@headlessui/react";
import { clsx, cn } from "cn";
import { useId, useState } from "react";
import { CustomButton } from "@/components/CustomButton";
import type { CreateOrUpdateLinkRequest, Link as LinkType } from "@/types/link";
import { useCreateLink } from "@/https/hooks/links/useCreateLink";
import { useUpdateLink } from "@/https/hooks/links/useUpdateLink";
import { queryKeys } from "@/config/queryKeys";

export default function AddOrUpdateLinkForm({ link }: { link?: LinkType }) {
  const [isOpen, setIsOpen] = useState(false);
  const { data: categories } = useGetAllCategories();
  const { trigger: addLink, isMutating: isAddingLink } = useCreateLink();
  const { trigger: updateLink, isMutating: isUpdatingLink } = useUpdateLink();
  const isEditing = link !== undefined;
  const isSaving = isAddingLink || isUpdatingLink;
  const formId = useId();

  const {
    register,
    handleSubmit,
    reset,
    control,
    formState: { errors },
  } = useForm<CreateOrUpdateLinkRequest>({
    defaultValues: {
      name: link?.name ?? "",
      linkUrl: link?.linkUrl ?? "",
      categoryId: link?.categoryId ?? "",
    } as CreateOrUpdateLinkRequest,
  });

  function open() {
    setIsOpen(true);
  }

  function close() {
    setIsOpen(false);
    reset();
  }

  function notifySuccess(response: { message: string }) {
    void mutate(queryKeys.links);
    toast.success(response.message);
  }

  const onSubmit: SubmitHandler<CreateOrUpdateLinkRequest> = (data) => {
    const body = { ...data, categoryId: Number(data.categoryId) };

    if (link) {
      updateLink(
        { id: link.id, body },
        {
          onSuccess: (response) => {
            notifySuccess(response);
            setIsOpen(false);
          },
        },
      );
    } else {
      addLink(body, {
        onSuccess: (response) => {
          notifySuccess(response);
          close();
        },
      });
    }
  };

  return (
    <>
      <CustomButton
        onClick={open}
        variant="ghost"
        className={cn(isEditing ? "px-0" : "gap-0")}
        aria-label={isEditing ? "Edit link" : undefined}
      >
        {isEditing ? <Pen height={14} /> : <Link height={16} />}
        {isEditing ? null : "Add Link"}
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
              className="w-full max-w-md rounded-xl bg-white/5 p-6 backdrop-blur-2xl duration-300 ease-out data-closed:transform-[scale(95%)] data-closed:opacity-0"
            >
              <Fieldset className="space-y-6 p-6">
                <Legend className="text-base/7 font-semibold text-white">
                  {isEditing ? "Edit link" : "Link details"}
                </Legend>

                <form
                  id={formId}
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
                      disabled={isSaving}
                      className={clsx(
                        "block w-full rounded-lg border bg-white/5 px-3 py-1.5 text-sm/6 text-white",
                        "focus:not-data-focus:outline-none data-focus:outline-2 data-focus:-outline-offset-2 data-focus:outline-white/25",
                        errors.name
                          ? "border-destructive"
                          : "border-transparent",
                      )}
                    />
                  </Field>

                  <Field>
                    <Label className="pl-1 text-sm/6 font-medium text-white">
                      Category
                      <span className="text-destructive text-base">*</span>
                    </Label>
                    <div className="relative">
                      <Controller
                        name="categoryId"
                        control={control}
                        rules={{ required: true }}
                        render={({ field }) => (
                          <Select
                            {...field}
                            value={field.value}
                            onChange={field.onChange}
                            aria-invalid={!!errors.categoryId}
                            disabled={isSaving}
                            className={clsx(
                              "block w-full appearance-none rounded-lg border bg-white/5 px-3 py-1.5 pr-9 text-sm/6 text-white",
                              "focus:not-data-focus:outline-none data-focus:outline-2 data-focus:-outline-offset-2 data-focus:outline-white/25",
                              // Make the text of each option black on Windows
                              "*:text-black",
                              errors.categoryId
                                ? "border-destructive"
                                : "border-transparent",
                            )}
                          >
                            <option value="">Select a category</option>
                            {categories?.data?.map(({ id, name }) => (
                              <option key={id} value={id}>
                                {name}
                              </option>
                            ))}
                          </Select>
                        )}
                      />
                      <ChevronDownIcon
                        className="pointer-events-none absolute top-1/2 right-2.5 size-4 -translate-y-1/2 text-white/60"
                        aria-hidden="true"
                      />
                    </div>
                  </Field>

                  <Field>
                    <Label className="pl-1 text-sm/6 font-medium text-white">
                      URL
                      <span className="text-destructive text-base">*</span>
                    </Label>
                    <Textarea
                      {...register("linkUrl", { required: true })}
                      aria-invalid={!!errors.linkUrl}
                      disabled={isSaving}
                      className={clsx(
                        "block w-full resize-none rounded-lg border bg-white/5 px-3 py-1.5 text-sm/6 text-white focus:not-data-focus:outline-none data-focus:outline-2 data-focus:-outline-offset-2 data-focus:outline-white/25",
                        errors.linkUrl
                          ? "border-destructive"
                          : "border-transparent",
                      )}
                      rows={3}
                    />
                  </Field>
                </form>

                <div className="float-end flex items-center gap-x-2">
                  <CustomButton
                    type="button"
                    variant="secondary"
                    onClick={close}
                    disabled={isSaving}
                  >
                    Cancel
                  </CustomButton>
                  <CustomButton
                    form={formId}
                    type="submit"
                    variant="primary"
                    disabled={isSaving}
                  >
                    {isSaving
                      ? "Saving…"
                      : isEditing
                        ? "Save changes"
                        : "Add link"}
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
