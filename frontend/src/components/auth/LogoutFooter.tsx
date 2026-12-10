import { Form } from "react-router";
import { LogOut } from "lucide-react";
import { Button } from "@/components/ui/button";
import { cn } from "cn";

type LogoutFooterProps = {
  className?: string;
};

export function LogoutFooter({ className }: LogoutFooterProps) {
  return (
    <footer className={cn("w-full mt-4 max-w-4xl flex justify-center md:justify-end", className)}>
      <Form method="post" replace>
        <Button type="submit" variant="ghost">
          <LogOut />
          Log out
        </Button>
      </Form>
    </footer>
  );
}
