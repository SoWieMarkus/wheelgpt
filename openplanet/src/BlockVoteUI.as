// Block Vote window: one window for the streamer, also seen by viewers on
// stream. State and logic are in BlockVote.as.

namespace BlockVote
{
    const vec4 COLOR_TWITCH = vec4(0.569f, 0.275f, 1.0f, 1.0f);
    const vec4 COLOR_GO = vec4(0.18f, 0.62f, 0.31f, 1.0f);
    // Width of the live tally in the control window.
    const float TALLY_WIDTH = 340;

    vec4 Scale(const vec4 &in c, float f)
    {
        return vec4(Math::Min(c.x * f, 1.0f), Math::Min(c.y * f, 1.0f), Math::Min(c.z * f, 1.0f), c.w);
    }

    bool ColoredButton(const string &in label, const vec4 &in color)
    {
        UI::PushStyleColor(UI::Col::Button, color);
        UI::PushStyleColor(UI::Col::ButtonHovered, Scale(color, 1.2f));
        UI::PushStyleColor(UI::Col::ButtonActive, Scale(color, 0.85f));
        bool clicked = UI::Button(label);
        UI::PopStyleColor(3);
        return clicked;
    }

    void Tooltip(const string &in text)
    {
        if (!UI::IsItemHovered()) return;
        UI::BeginTooltip();
        UI::Text(text);
        UI::EndTooltip();
    }

    string Percent(int votes)
    {
        if (totalVotes <= 0) return "0%";
        return int(Math::Round(100.0f * float(votes) / float(totalVotes))) + "%";
    }

    string Shorten(const string &in text, int maxChars)
    {
        if (int(text.Length) <= maxChars) return text;
        return text.SubStr(0, maxChars - 3) + "...";
    }

    // Per option a text row ("1  Name" left, "5  42%" in a fixed column on the
    // right) and a thin bar below. The text is not drawn inside the bar:
    // ImGui puts progress bar text right after the filled part, so it would
    // jump around whenever the votes change.
    // With previewButtons, each row gets an eye button that puts the block on
    // the cursor.
    void RenderTally(float width, float barHeight, bool previewButtons = false)
    {
        float votesColumn = width * (previewButtons ? 0.66f : 0.76f);
        int maxNameChars = int(width / (UI::GetTextLineHeight() * 0.55f)) - 6;
        UI::PushStyleColor(UI::Col::PlotHistogram, COLOR_TWITCH);
        for (uint i = 0; i < live.Length; i++)
        {
            auto o = live[i];
            float fraction = totalVotes > 0 ? float(o.votes) / float(totalVotes) : 0.0f;
            bool previewing = previewButtons && int(i) == previewIndex;
            float rowX = UI::GetCursorPos().x;
            UI::Text("\\$a7f" + (i + 1) + (previewing ? "\\$ff0  " : "\\$z  ") + Shorten(o.name, Math::Max(maxNameChars, 8)));
            UI::SameLine(rowX + votesColumn);
            UI::Text(o.votes + "  \\$bbb" + Percent(o.votes));
            if (previewButtons)
            {
                UI::SameLine(rowX + width - 28);
                if (UI::Button(Icons::Eye + "##livepreview" + i)) PreviewSlot(i);
                Tooltip("Put it on your cursor for " + Setting_BlockVote_PreshowSeconds + "s, so viewers see it in your map");
            }
            UI::ProgressBar(fraction, vec2(width, barHeight), "");
        }
        UI::PopStyleColor();
    }

    void RenderWindow()
    {
        if (!Setting_BlockVote_ShowWindow || !InEditor()) return;
        UI::SetNextWindowSize(400, 0, UI::Cond::FirstUseEver);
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

    void RenderStatus()
    {
        string reason = StatusMessage();
        if (reason.Length == 0)
        {
            UI::Text("\\$4c4" + Icons::CheckCircle + "\\$z Connected - votes run as Twitch polls.");
            return;
        }
        UI::TextWrapped("\\$f80" + Icons::ExclamationTriangle + "\\$z " + reason);
    }

    void RenderVoteTab()
    {
        RenderStatus();
        UI::Separator();
        // Exactly one stage at a time.
        if (pending !is null) RenderPendingStage();
        else if (running) RenderRunningStage();
        else if (rolled.Length == 0) RenderEmptyStage();
        else RenderCandidatesStage();
        if (pending is null) RenderLastWinner();
    }

    // The last winner stays here, in case another block got selected by accident.
    void RenderLastWinner()
    {
        if (lastWinner is null) return;
        UI::Separator();
        if (SelectRow(Icons::Trophy, "Last winner", lastWinner.name, lastWinner.path, "Select (" + KeyName() + ")", "lastwinner"))
        {
            SelectLastWinner();
        }
    }

    void RenderVoteOptionsButton()
    {
        if (UI::Button(Icons::Cog + "##voteoptions")) UI::OpenPopup("BlockVoteOptions");
        Tooltip("Vote options");
        if (UI::BeginPopup("BlockVoteOptions"))
        {
            UI::SetNextItemWidth(160);
            Setting_BlockVote_Options = UI::SliderInt("Blocks per vote", Setting_BlockVote_Options, 2, 5);
            UI::SetNextItemWidth(160);
            Setting_BlockVote_Duration = UI::SliderInt("Vote seconds", Setting_BlockVote_Duration, 15, 300);
            Setting_BlockVote_AutoPreshow = UI::Checkbox("Preview all on the cursor after rolling", Setting_BlockVote_AutoPreshow);
            UI::SetNextItemWidth(160);
            Setting_BlockVote_PreshowSeconds = UI::SliderInt("Preview seconds", Setting_BlockVote_PreshowSeconds, 1, 10);
            UI::EndPopup();
        }
    }

    void RenderEmptyStage()
    {
        UI::TextDisabled("Roll random blocks, show them to chat, then let chat vote.");
        UI::BeginDisabled(palette.Length == 0);
        if (ColoredButton(Icons::Random + " New vote", COLOR_GO)) RollAll();
        Tooltip("Rolls " + Setting_BlockVote_Options + " random blocks. Start the Twitch poll afterwards.");
        UI::EndDisabled();
        UI::SameLine();
        RenderVoteOptionsButton();
        UI::TextDisabled(Setting_BlockVote_Duration + "s vote  -  " + AllowedBlockCount() + " of " + palette.Length + " blocks allowed");
    }

    void RenderCandidatesStage()
    {
        if (UI::BeginTable("BlockVoteCandidates", 3, UI::TableFlags::SizingFixedFit | UI::TableFlags::RowBg))
        {
            UI::TableSetupColumn("#");
            UI::TableSetupColumn("Block");
            UI::TableSetupColumn("");
            for (uint i = 0; i < rolled.Length; i++)
            {
                auto o = rolled[i];
                bool previewing = int(i) == previewIndex;
                UI::TableNextRow();

                UI::TableNextColumn();
                UI::Text("\\$a7f" + (i + 1));

                UI::TableNextColumn();
                UI::Text((previewing ? "\\$ff0" + Icons::Eye + " " : "") + o.name);
                UI::TextDisabled(o.path);

                UI::TableNextColumn();
                if (UI::Button(Icons::Eye + "##preview" + i)) PreviewSlot(i);
                Tooltip("Put it on your cursor for " + Setting_BlockVote_PreshowSeconds + "s, so viewers see it in your map");
                UI::SameLine();
                if (UI::Button(Icons::Random + "##reroll" + i)) RerollSlot(i);
                Tooltip("Roll another block for this slot and put it on your cursor");
            }
            UI::EndTable();
        }

        if (UI::Button(Icons::Refresh + " Randomize again")) RollAll();
        Tooltip("Roll new blocks for every slot");
        UI::SameLine();
        RenderPreviewAllButton();
        UI::SameLine();
        if (UI::Button(Icons::Times + " Clear")) ClearRolled();
        UI::SameLine();
        RenderVoteOptionsButton();

        UI::BeginDisabled(!IsReady() || busy || rolled.Length < 2);
        if (ColoredButton(Icons::Play + " Start vote (" + Setting_BlockVote_Duration + "s)", COLOR_GO)) startnew(StartVote);
        UI::EndDisabled();
    }

    void RenderRunningStage()
    {
        UI::Text(Icons::Twitch + " Vote running  \\$bbb" + RemainingSeconds() + "s left  -  "
            + totalVotes + (totalVotes == 1 ? " vote" : " votes"));
        UI::PushStyleColor(UI::Col::PlotHistogram, Scale(COLOR_TWITCH, 0.7f));
        UI::ProgressBar(RemainingFraction(), vec2(TALLY_WIDTH, 4), "");
        UI::PopStyleColor();
        RenderTally(TALLY_WIDTH, 8, true);
        RenderPreviewAllButton();
        UI::SameLine();
        UI::BeginDisabled(busy);
        if (UI::Button(Icons::Times + " Cancel vote")) startnew(CancelVote);
        UI::EndDisabled();
    }

    // "Preview all", or "Stop preview" while a preview runs.
    void RenderPreviewAllButton()
    {
        if (previewRunning)
        {
            if (UI::Button(Icons::Stop + " Stop preview")) StopPreview();
            return;
        }
        if (UI::Button(Icons::Eye + " Preview all")) PreviewAll();
        Tooltip("Put each block on your cursor for " + Setting_BlockVote_PreshowSeconds + "s");
    }

    void RenderPendingStage()
    {
        UI::Text("\\$a7f" + Icons::Trophy + " Chat picked");
        UI::PushFontSize(20);
        UI::Text("\\$0f0" + pending.name);
        UI::PopFontSize();
        if (pending.path.Length > 0) UI::TextDisabled(pending.path);
        if (winnerShare >= 0) UI::TextDisabled(int(Math::Round(winnerShare * 100)) + "% of " + totalVotes + " votes");
        else UI::TextDisabled("Nobody voted, the dice decided.");
        UI::TextWrapped(AutoSelectHint());
        if (ColoredButton(Icons::Check + " Select now (" + KeyName() + ")", COLOR_GO)) ApplyPending();
        UI::SameLine();
        if (UI::Button(Icons::Times + " Dismiss")) DismissPending();
    }

    void RenderRandomTab()
    {
        UI::TextDisabled("Put a random block from the allowed categories on your cursor.");
        UI::BeginDisabled(palette.Length == 0);
        if (ColoredButton(Icons::Random + " Random block", COLOR_TWITCH)) PickRandomBlock();
        UI::EndDisabled();
        UI::SameLine();
        UI::TextDisabled(AllowedBlockCount() + " of " + palette.Length + " blocks allowed");
        if (lastRandom !is null)
        {
            UI::Separator();
            if (SelectRow(Icons::Random, "Last random block", lastRandom.name, lastRandom.path, "Select", "lastrandom"))
            {
                SetCursor(lastRandom.id);
            }
        }
    }

    // "<icon> Label: Name [Select]" with the path below. Returns true when Select was clicked.
    bool SelectRow(const string &in icon, const string &in label, const string &in name, const string &in path,
        const string &in button, const string &in id)
    {
        UI::Text("\\$a7f" + icon + "\\$z " + label + ": " + name);
        UI::SameLine();
        bool clicked = UI::Button(Icons::Check + " " + button + "##" + id);
        Tooltip("Put this block on your cursor");
        if (path.Length > 0) UI::TextDisabled(path);
        return clicked;
    }

    void RenderCategoriesTab()
    {
        UI::TextDisabled("Rolls and random blocks only use the checked categories.");
        if (UI::Button("All")) SetAllExcluded(false);
        UI::SameLine();
        if (UI::Button("None")) SetAllExcluded(true);
        UI::SameLine();
        if (UI::Button(Icons::Refresh + " Reload blocks")) LoadPalette();
        Tooltip("Reload after adding or removing blocks or mods");

        if (categories.Length == 0)
        {
            UI::TextDisabled("No blocks loaded yet.");
            return;
        }
        if (UI::BeginTable("BlockVoteCategories", 2, UI::TableFlags::SizingStretchSame))
        {
            for (uint i = 0; i < categories.Length; i++)
            {
                UI::TableNextColumn();
                bool allowed = !IsExcluded(categories[i]);
                bool next = UI::Checkbox(Humanize(categories[i]) + "  \\$888" + categoryCounts[i] + "##cat" + i, allowed);
                if (next != allowed) SetExcluded(categories[i], !next);
            }
            UI::EndTable();
        }
    }
}

const string BLOCK_VOTE_ENABLE_HINT = "Block Vote is off. Turn it on in Openplanet > Settings > WheelGPT Plugin > Block Vote > Enable Block Vote.";

void RenderMenu()
{
    if (!Setting_BlockVote_Enabled)
    {
        // Still listed, so streamers find the feature and how to turn it on.
        if (UI::MenuItem("\\$888" + Icons::Cube + " WheelGPT Block Vote (off)"))
        {
            UI::ShowNotification("WheelGPT Block Vote", BLOCK_VOTE_ENABLE_HINT, 10000);
        }
        if (UI::IsItemHovered())
        {
            UI::BeginTooltip();
            UI::Text(BLOCK_VOTE_ENABLE_HINT);
            UI::EndTooltip();
        }
        return;
    }
    if (UI::MenuItem(Icons::Cube + " WheelGPT Block Vote", "", Setting_BlockVote_ShowWindow))
    {
        Setting_BlockVote_ShowWindow = !Setting_BlockVote_ShowWindow;
    }
}

void RenderInterface()
{
    BlockVote::RenderWindow();
}

void Render()
{
    BlockVote::TrackInput();
}

// A new token or backend URL is checked right away, not after the idle interval.
void OnSettingsChanged()
{
    BlockVote::fetchNow = true;
    BlockVote::excludedLoaded = false;
}

UI::InputBlocking OnKeyPress(bool down, VirtualKey key)
{
    return BlockVote::OnKey(down, key);
}
