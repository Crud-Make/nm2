import { getRouteApi } from "@tanstack/react-router";

import { EditorDaMinuta } from "@/features/minutonm/editor";

const rota = getRouteApi("/autenticada/minutas/$minutaId");

export function RotaEditorDaMinuta() {
  const { minutaId } = rota.useParams();
  return <EditorDaMinuta minutaId={minutaId} />;
}
