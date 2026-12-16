import { cn } from "cn";

export default function Title({
  children,
  className,
}: {
  children: React.ReactNode;
  className?: string;
}) {
  return <h2 className={cn("text-5xl text-white", className)}>{children}</h2>;
}
