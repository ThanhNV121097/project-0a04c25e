import { T } from "../editable";
import PageTitle from "./PageTitle";
import ChartCard from "./ChartCard";

/** What anyone who is not an admin sees in the admin area: no figures and no way into the tables. */
export default function AdminsOnly() {
  return (
    <>
      <PageTitle k="pages.admin.denied.title" testid="admin-denied" />
      <ChartCard title={<T k="pages.admin.denied.card" />}>
        <p className="max-w-[60ch] text-body"><T k="pages.admin.denied.line" /></p>
      </ChartCard>
    </>
  );
}
