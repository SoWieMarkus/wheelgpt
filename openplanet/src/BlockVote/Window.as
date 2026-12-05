namespace BlockVote
{
    namespace Window
    {
        const int MIN_PREVIEW_SECONDS = 1;
        const int MAX_PREVIEW_SECONDS = 10;

        const float WINDOW_WIDTH = 400;
        const float SLIDER_WIDTH = 160;
        const float RESULTS_WIDTH = 340;
        // Width of a result's vote bar, which shows the percentage.
        const float RESULT_BAR_WIDTH = 90;
        // Marks the block that is on the cursor during a preview (yellow).
        const string PREVIEW_HIGHLIGHT = "\\$ff0";

        // A green button, so "Start vote" stands out.
        bool StartVoteButton(const string &in label)
        {
            UI::PushStyleColor(UI::Col::Button, vec4(0.18f, 0.62f, 0.31f, 1.0f));
            UI::PushStyleColor(UI::Col::ButtonHovered, vec4(0.22f, 0.74f, 0.37f, 1.0f));
            UI::PushStyleColor(UI::Col::ButtonActive, vec4(0.15f, 0.53f, 0.26f, 1.0f));
            bool clicked = UI::Button(label);
            UI::PopStyleColor(3);
            return clicked;
        }

        bool SelectRow(const string &in icon, const string &in label, const string &in name, const string &in category,
            const string &in button, const string &in id)
        {
            UI::Text(icon + " " + label + ": " + name);
            UI::SameLine();
            bool clicked = UI::Button(Icons::Check + " " + button + "##" + id);
            if (category.Length > 0) UI::TextDisabled(category);
            return clicked;
        }

        void Render()
        {
            if (!Setting_BlockVote_ShowWindow || !Editor::IsOpen()) return;
            UI::SetNextWindowSize(WINDOW_WIDTH, 0, UI::Cond::FirstUseEver);
            if (!UI::Begin(Icons::Cube + " WheelGPT Block Vote###WheelGPTBlockVote", Setting_BlockVote_ShowWindow,
                UI::WindowFlags::NoCollapse | UI::WindowFlags::AlwaysAutoResize))
            {
                UI::End();
                return;
            }

            // Openplanet's BeginTabBar returns void: always pair it with EndTabBar.
            UI::BeginTabBar("BlockVoteTabs");
            if (UI::BeginTabItem(Icons::Twitch + " Chat vote"))
            {
                RenderVoteTab();
                UI::EndTabItem();
            }
            if (UI::BeginTabItem(Icons::Random + " Random"))
            {
                RenderRandomTab();
                UI::EndTabItem();
            }
            if (UI::BeginTabItem(Icons::Filter + " Categories"))
            {
                RenderCategoriesTab();
                UI::EndTabItem();
            }
            UI::EndTabBar();
            UI::End();
        }

        void RenderAvailability()
        {
            string reason = UnavailableReason();
            if (reason.Length == 0)
            {
                UI::Text(Icons::CheckCircle + " Connected - votes run as Twitch polls.");
                return;
            }
            UI::TextWrapped(Icons::ExclamationTriangle + " " + reason);
            // Lets the user refresh the readiness state of the channel (e.g. they granted permissions for twitch votes in the wheelgpt dashboard)
            if (UI::Button(Icons::Refresh + " Check again")) Poll::fetchNow = true;
        }

        void RenderRandomTab()
        {
            UI::TextDisabled("Put a random block from the allowed categories on your cursor.");
            UI::BeginDisabled(Inventory::blocks.Length == 0);
            if (UI::Button(Icons::Random + " Random block")) Inventory::PickRandom();
            UI::EndDisabled();
            if (Inventory::lastRandom !is null)
            {
                UI::Separator();
                if (SelectRow(Icons::Random, "Last random block", Inventory::lastRandom.name, Humanize(Inventory::lastRandom.category), "Select", "lastrandom"))
                {
                    Editor::SetCursor(Inventory::lastRandom.id);
                }
            }
        }

        void RenderCategoriesTab()
        {
            UI::TextDisabled("Rolls and random blocks only use the checked categories.");
            if (UI::Button("All")) Categories::SetAllExcluded(false);
            UI::SameLine();
            if (UI::Button("None")) Categories::SetAllExcluded(true);

            if (Inventory::categories.Length == 0)
            {
                UI::TextDisabled("No blocks loaded yet.");
                return;
            }
            if (UI::BeginTable("BlockVoteCategories", 2, UI::TableFlags::SizingStretchSame))
            {
                for (uint i = 0; i < Inventory::categories.Length; i++)
                {
                    UI::TableNextColumn();
                    bool allowed = !Categories::IsExcluded(Inventory::categories[i]);
                    bool next = UI::Checkbox(Humanize(Inventory::categories[i]) + "##cat" + i, allowed);
                    if (next != allowed) Categories::SetExcluded(Inventory::categories[i], !next);
                }
                UI::EndTable();
            }
        }

        void RenderVoteTab()
        {
            RenderAvailability();
            UI::Separator();
            // Exactly one stage at a time.
            if (Winner::pending !is null) RenderPendingStage();
            else if (Poll::IsRunning()) RenderRunningStage();
            else if (Candidates::list.Length == 0) RenderEmptyStage();
            else RenderCandidatesStage();
            if (Winner::pending is null) RenderLastWinner();
        }

        // The last winner stays here, in case another block got selected by accident.
        void RenderLastWinner()
        {
            if (Winner::last is null) return;
            UI::Separator();
            if (SelectRow(Icons::Trophy, "Last winner", Winner::last.name, Winner::last.category, "Select", "lastwinner"))
            {
                Winner::SelectLast();
            }
        }

        void RenderPollOptionsButton()
        {
            if (UI::Button(Icons::Cog + "##PollOptions")) UI::OpenPopup("BlockPollOptions");
            if (UI::BeginPopup("BlockPollOptions"))
            {
                UI::SetNextItemWidth(SLIDER_WIDTH);
                Setting_BlockVote_Options = UI::SliderInt("Blocks per vote", Setting_BlockVote_Options, Poll::MIN_REQUIRED_POLL_OPTIONS, Poll::MAX_POLL_OPTIONS);
                UI::SetNextItemWidth(SLIDER_WIDTH);
                Setting_BlockVote_Duration = UI::SliderInt("Vote seconds", Setting_BlockVote_Duration, Poll::MIN_VOTE_SECONDS, Poll::MAX_VOTE_SECONDS);
                Setting_BlockVote_AutoPreshow = UI::Checkbox("Preview all on the cursor after rolling", Setting_BlockVote_AutoPreshow);
                UI::SetNextItemWidth(SLIDER_WIDTH);
                Setting_BlockVote_PreshowSeconds = UI::SliderInt("Preview seconds", Setting_BlockVote_PreshowSeconds, MIN_PREVIEW_SECONDS, MAX_PREVIEW_SECONDS);
                UI::EndPopup();
            }
        }

        void RenderEmptyStage()
        {
            UI::TextDisabled("Roll random blocks, show them to chat, then let chat vote.");
            UI::BeginDisabled(Inventory::blocks.Length == 0);
            if (UI::Button(Icons::Random + " New vote")) Candidates::Roll();
            UI::EndDisabled();
            UI::SameLine();
            RenderPollOptionsButton();
            UI::TextDisabled(Setting_BlockVote_Duration + "s vote");
        }

        void RenderCandidatesStage()
        {
            if (UI::BeginTable("BlockVoteCandidates", 3, UI::TableFlags::SizingFixedFit | UI::TableFlags::RowBg))
            {
                UI::TableSetupColumn("#");
                UI::TableSetupColumn("Block");
                UI::TableSetupColumn("");
                for (uint i = 0; i < Candidates::list.Length; i++)
                {
                    auto o = Candidates::list[i];
                    bool previewing = int(i) == Preview::index;
                    UI::TableNextRow();

                    UI::TableNextColumn();
                    UI::Text(tostring(i + 1));

                    UI::TableNextColumn();
                    UI::Text((previewing ? PREVIEW_HIGHLIGHT + Icons::Eye + " " : "") + o.name);
                    UI::TextDisabled(o.category);

                    UI::TableNextColumn();
                    if (UI::Button(Icons::Eye + "##preview" + i)) Preview::Slot(i);
                    UI::SameLine();
                    if (UI::Button(Icons::Random + "##reroll" + i)) Candidates::Reroll(i);
                }
                UI::EndTable();
            }

            if (UI::Button(Icons::Refresh + " Randomize again")) Candidates::Roll();
            UI::SameLine();
            RenderPreviewAllButton();
            UI::SameLine();
            if (UI::Button(Icons::Times + " Clear")) Candidates::Clear();
            UI::SameLine();
            RenderPollOptionsButton();

            UI::BeginDisabled(!IsReady() || Poll::busy || Candidates::list.Length < Poll::MIN_REQUIRED_POLL_OPTIONS);
            if (StartVoteButton(Icons::Play + " Start vote (" + Setting_BlockVote_Duration + "s)")) startnew(Poll::Start);
            UI::EndDisabled();
        }

        void RenderRunningStage()
        {
            auto poll = Poll::current;
            UI::Text(Icons::Twitch + " Vote running  " + poll.RemainingSeconds() + "s left  -  "
                + poll.totalVotes + (poll.totalVotes == 1 ? " vote" : " votes"));
            UI::ProgressBar(poll.RemainingFraction(), vec2(RESULTS_WIDTH, 4), "");
            RenderResults();
            RenderPreviewAllButton();
            UI::SameLine();
            UI::BeginDisabled(Poll::busy);
            if (UI::Button(Icons::Times + " Cancel vote")) startnew(Poll::Cancel);
            UI::EndDisabled();
        }

        // "Preview all", or "Stop preview" while a preview runs.
        void RenderPreviewAllButton()
        {
            if (Preview::running)
            {
                if (UI::Button(Icons::Stop + " Stop preview")) Preview::Stop();
                return;
            }
            if (UI::Button(Icons::Eye + " Preview all")) Preview::All();
        }

        void RenderPendingStage()
        {
            auto poll = Poll::current;
            UI::Text(Icons::Trophy + " Chat picked");
            UI::Text(Winner::pending.name);
            if (Winner::pending.category.Length > 0) UI::TextDisabled(Winner::pending.category);
            if (poll !is null && poll.totalVotes > 0) UI::TextDisabled(poll.Percent(Winner::pending.votes) + " of " + poll.totalVotes + " votes");
            else UI::TextDisabled("Nobody voted, the dice decided.");
            if (Setting_BlockVote_AutoSelectWinner) UI::TextDisabled("Selected automatically.");
            if (UI::Button(Icons::Check + " Select now")) Winner::Apply();
            UI::SameLine();
            if (UI::Button(Icons::Times + " Dismiss")) @Winner::pending = null;
        }

        void RenderResults()
        {
            auto poll = Poll::current;
            if (!UI::BeginTable("BlockVoteResults", 4, UI::TableFlags::SizingFixedFit | UI::TableFlags::RowBg)) return;
            for (uint i = 0; i < poll.options.Length; i++)
            {
                auto o = poll.options[i];
                float fraction = poll.totalVotes > 0 ? float(o.votes) / float(poll.totalVotes) : 0.0f;
                UI::TableNextRow();

                UI::TableNextColumn();
                UI::Text(tostring(i + 1));

                UI::TableNextColumn();
                UI::Text((int(i) == Preview::index ? PREVIEW_HIGHLIGHT : "") + o.name);

                UI::TableNextColumn();
                UI::ProgressBar(fraction, vec2(RESULT_BAR_WIDTH, 0), poll.Percent(o.votes));

                UI::TableNextColumn();
                if (UI::Button(Icons::Eye + "##livepreview" + i)) Preview::Slot(i);
            }
            UI::EndTable();
        }
    }
}
