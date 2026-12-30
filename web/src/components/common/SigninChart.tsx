import * as React from "react";
import i18next from "i18next";
import {Bar, BarChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis} from "recharts";
import {Link} from "react-router-dom";
import {Card, CardContent, CardHeader, CardTitle} from "@/components/ui/card";

interface DayCount {
  date: string;
  count: number;
}

const DAYS = 30;

/** One entry per day up to `lastDay`; the server leaves out the days without a sign-in. */
function fillDays(data: DayCount[], lastDay: string): DayCount[] {
  const counts = new Map(data.map((item) => [item.date, item.count]));
  const end = Date.parse(`${lastDay}T00:00:00Z`);
  return Array.from({length: DAYS}, (_, i) => {
    const date = new Date(end - (DAYS - 1 - i) * 86400000).toISOString().slice(0, 10);
    return {date, count: counts.get(date) ?? 0};
  });
}

function formatDay(date: string, options: Intl.DateTimeFormatOptions) {
  return new Date(`${date}T00:00:00Z`).toLocaleDateString(i18next.language, {timeZone: "UTC", ...options});
}

export function SigninChart({data, lastDay}: {data: DayCount[]; lastDay: string}) {
  const days = React.useMemo(() => fillDays(data, lastDay), [data, lastDay]);
  const total = days.reduce((sum, day) => sum + day.count, 0);
  const today = days[days.length - 1].count;
  const name = i18next.t("home:Sign-ins");

  return (
    <Card id="signins">
      <CardHeader className="flex-row flex-wrap items-baseline justify-between gap-x-6 gap-y-1 space-y-0">
        <CardTitle className="text-base">{i18next.t("home:Sign-ins, past 30 days")}</CardTitle>
        <p className="text-sm text-muted-foreground">
          <span className="font-semibold tabular-nums text-foreground">{total}</span> {i18next.t("home:in total")}
          <span className="mx-2" aria-hidden>·</span>
          <span className="font-semibold tabular-nums text-foreground">{today}</span> {i18next.t("home:today")}
          <span className="mx-2" aria-hidden>·</span>
          <Link to="/records" className="underline underline-offset-4 hover:text-foreground">
            {i18next.t("general:Records")}
          </Link>
        </p>
      </CardHeader>
      <CardContent>
        <div className="h-[220px] w-full">
          <ResponsiveContainer width="100%" height="100%">
            <BarChart data={days} margin={{top: 8, right: 8, bottom: 0, left: 0}} accessibilityLayer>
              <CartesianGrid vertical={false} className="stroke-border" />
              <XAxis
                dataKey="date"
                tickFormatter={(date) => formatDay(date, {day: "numeric", month: "short"})}
                tick={{fontSize: 11}}
                tickLine={false}
                interval="equidistantPreserveStart"
                minTickGap={16}
                className="fill-muted-foreground"
              />
              <YAxis tick={{fontSize: 11}} tickLine={false} axisLine={false} width={36} allowDecimals={false} className="fill-muted-foreground" />
              <Tooltip
                cursor={{fill: "hsl(var(--muted))"}}
                labelFormatter={(date) => formatDay(String(date), {weekday: "long", day: "numeric", month: "long"})}
                contentStyle={{
                  background: "hsl(var(--popover))",
                  border: "1px solid hsl(var(--border))",
                  borderRadius: 8,
                  fontSize: 12,
                }}
                itemStyle={{color: "hsl(var(--popover-foreground))"}}
              />
              <Bar dataKey="count" name={name} fill="hsl(var(--chart-1))" radius={[4, 4, 0, 0]} maxBarSize={24} />
            </BarChart>
          </ResponsiveContainer>
        </div>
      </CardContent>
    </Card>
  );
}
