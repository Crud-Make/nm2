import { cn } from "cn";

import type { Material } from "../api/conhecimento";
import { estadoEmFrase } from "../formatacao";

const COR: Partial<Record<Material["estado"], string>> = {
  pronta: "font-medium text-foreground",
  falhou: "text-destructive",
  sem_texto: "text-atencao",
  sem_credencial: "text-atencao",
};

export function EstadoDoMaterial({ material }: { material: Material }) {
  const { frase, motivo } = estadoEmFrase(material);
  return (
    <div className="min-w-0">
      <p
        className={cn(
          "text-sm",
          COR[material.estado] ?? "text-muted-foreground",
        )}
      >
        {frase}
      </p>
      {motivo !== undefined && (
        <p className="text-xs text-muted-foreground">{motivo}</p>
      )}
    </div>
  );
}
