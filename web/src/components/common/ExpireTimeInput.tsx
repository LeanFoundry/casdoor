import * as React from "react";
import dayjs from "dayjs";
import i18next from "i18next";
import {Button} from "@/components/ui/button";
import {Input} from "@/components/ui/input";

const RFC3339 = /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d+)?(Z|[+-]\d{2}:\d{2})$/;

/** Picks an expiration time and stores it in RFC 3339, the only format the server reads; "" never expires. */
export function ExpireTimeInput({value, disabled, onChange}: {value?: string; disabled?: boolean; onChange: (value: string) => void}) {
  // what is being typed: a year has its first digits before it is a year
  const [draft, setDraft] = React.useState<string | null>(null);
  const valid = !value || (RFC3339.test(value) && dayjs(value).isValid());

  return (
    <div className="flex flex-wrap items-center gap-2">
      <Input
        type="datetime-local"
        className="w-auto"
        disabled={disabled}
        value={draft ?? (value && valid ? dayjs(value).format("YYYY-MM-DDTHH:mm") : "")}
        onChange={(e) => {
          const next = e.target.value;
          setDraft(next);
          if (!next) {
            onChange("");
          } else if (/^[1-9]\d{3}-/.test(next)) {
            onChange(dayjs(next).format());
          }
        }}
        onBlur={() => setDraft(null)}
      />
      <Button variant="outline" disabled={disabled} onClick={() => {
        setDraft(null);
        onChange("");
      }}>
        {i18next.t("invitation:Never")}
      </Button>
      {!valid && <span className="text-sm text-destructive">{value}</span>}
    </div>
  );
}
