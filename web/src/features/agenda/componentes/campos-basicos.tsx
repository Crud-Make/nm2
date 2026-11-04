import type { ReactNode } from "react";

import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

export function Campo({
  id,
  rotulo,
  children,
}: {
  id: string;
  rotulo: string;
  children: ReactNode;
}) {
  return (
    <div className="space-y-1.5">
      <Label htmlFor={id}>{rotulo}</Label>
      {children}
    </div>
  );
}

export function Hora({
  id,
  rotulo,
  valor,
  aoMudar,
}: {
  id: string;
  rotulo: string;
  valor: string;
  aoMudar: (v: string) => void;
}) {
  return (
    <Campo id={id} rotulo={rotulo}>
      <Input id={id} type="time" required value={valor} onChange={(e) => aoMudar(e.target.value)} />
    </Campo>
  );
}

export function Numero({
  id,
  rotulo,
  valor,
  min,
  max,
  aoMudar,
}: {
  id: string;
  rotulo: string;
  valor: number;
  min: number;
  max: number;
  aoMudar: (v: number) => void;
}) {
  return (
    <Campo id={id} rotulo={rotulo}>
      <Input
        id={id}
        type="number"
        required
        min={min}
        max={max}
        value={valor}
        onChange={(e) => aoMudar(e.target.valueAsNumber)}
      />
    </Campo>
  );
}
