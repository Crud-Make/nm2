import { useNavigate } from "@tanstack/react-router";

import { TelaDeAudiencias } from "@/features/audiencias";

export function RotaAudiencias() {
  const navegar = useNavigate();
  return (
    <TelaDeAudiencias
      aoAbrir={(id) => void navegar({ to: "/audiencias/$id", params: { id } })}
    />
  );
}
