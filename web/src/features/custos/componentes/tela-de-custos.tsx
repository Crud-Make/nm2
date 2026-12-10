import { cn } from "cn";
import { useState } from "react";

import { Cartoes } from "./cartoes";
import { ConsumoDaIA } from "./consumo-da-ia";
import { Servicos } from "./servicos";

const ABAS = [
  { id: "servicos", rotulo: "Valores e cobrança" },
  { id: "consumo", rotulo: "Consumo da IA" },
  { id: "cartoes", rotulo: "Cartões" },
] as const;

type Aba = (typeof ABAS)[number]["id"];

export function TelaDeCustos({ admin }: { admin: boolean }) {
  const [aba, setAba] = useState<Aba>("servicos");
  if (!admin)
    return (
      <div className="mx-auto max-w-md p-6 text-center">
        <p className="text-sm font-medium">Esta parte é só do administrador</p>
        <p className="mt-1 text-sm text-muted-foreground">
          O que o escritório paga pelos serviços é informação da direção.
        </p>
      </div>
    );
  return (
    <div className="mx-auto max-w-3xl space-y-4 p-6">
      <div>
        <h1 className="text-xl font-semibold">Custos de funcionamento</h1>
        <p className="text-sm text-muted-foreground">
          Os serviços que a plataforma usa, quanto custam e quanto a IA gastou.
        </p>
      </div>
      <div role="tablist" className="flex gap-1 border-b">
        {ABAS.map((a) => (
          <button
            key={a.id}
            type="button"
            role="tab"
            aria-selected={aba === a.id}
            onClick={() => setAba(a.id)}
            className={cn(
              "-mb-px border-b-2 px-3 py-2 text-sm",
              aba === a.id
                ? "border-primary font-medium"
                : "border-transparent text-muted-foreground",
            )}
          >
            {a.rotulo}
          </button>
        ))}
      </div>
      {aba === "servicos" && <Servicos />}
      {aba === "consumo" && <ConsumoDaIA />}
      {aba === "cartoes" && <Cartoes />}
    </div>
  );
}
