import { Link } from "react-router-dom";
import { T } from "../editable";
import AppShell from "../components/AppShell";
import PageTitle from "../components/PageTitle";
import HomeFigures from "../components/HomeFigures";
import HomeCharts from "../components/HomeCharts";
import HomePanels from "../components/HomePanels";
import Icon from "../components/Icon";
import { useOverviewFigures } from "../lib/mock/overview-dashboard-and-admin-platform-figures";
import { BTN } from "../lib/tone";

/** The overview: four figures, the spending line beside who is coming, meetups in progress beside what is next. */
export default function Home() {
  const data = useOverviewFigures();
  return (
    <AppShell>
      <PageTitle k="pages.home.title" testid="overview-title">
        <Link to="/meetups/new" data-magnetic className={BTN} data-testid="new-meetup">
          <Icon name="plus" size={16} /><T k="pages.home.newMeetup" />
        </Link>
      </PageTitle>
      <HomeFigures data={data} />
      <HomeCharts data={data} />
      <HomePanels data={data} />
    </AppShell>
  );
}
