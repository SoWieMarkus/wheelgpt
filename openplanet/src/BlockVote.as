// Block Vote: pick a random editor block, or let Twitch chat vote on the next
// block in a Twitch poll. Rolling and rerolling only happen here; nothing is
// sent to WheelGPT before "Start vote".

enum BlockVoteAutoSelect
{
    Off,
    WhenIdle,
    Always
}

class BlockEntry
{
    string id;
    string category;

    BlockEntry(const string &in id, const string &in category)
    {
        this.id = id;
        this.category = category;
    }
}

class VoteOption
{
    string id;
    string name;
    int votes = 0;

    VoteOption(const string &in id, const string &in name)
    {
        this.id = id;
        this.name = name;
    }
}

namespace BlockVote
{
    // How often the vote is fetched while it runs, and otherwise (status).
    const uint FETCH_RUNNING_MS = 2000;
    const uint FETCH_IDLE_MS = 20000;
    // No input for this long counts as idle (auto-select "When idle").
    const uint IDLE_MS = 1500;

    // ---------------------------------------------------------- state

    array<BlockEntry@> palette;
    array<string> categories;

    // Candidates rolled locally, not sent yet.
    array<VoteOption@> rolled;

    // ready | missing_scope | not_affiliate | unavailable | "" (unknown)
    string status = "";
    // The vote running on the server, mirrored from the API.
    bool running = false;
    int roundId = -1;
    array<VoteOption@> live;
    int totalVotes = 0;
    uint remainingMs = 0;
    uint remainingAt = 0;
    // The round this session started or saw running: only its result
    // becomes a pending pick.
    int trackedRoundId = -1;

    // The winner, waiting to be put on the cursor.
    VoteOption@ pending = null;

    // Preshow: the slots still to show and the one on the cursor now.
    array<int> preshowQueue;
    int preshowIndex = -1;
    bool preshowRunning = false;

    bool busy = false;
    bool fetchNow = true;
    vec2 lastMouse;
    uint lastInput = 0;

    // ---------------------------------------------------------- editor

    CGameCtnEditorFree@ GetEditor()
    {
        return cast<CGameCtnEditorFree>(GetApp().Editor);
    }

    CGameEditorPluginMapMapType@ GetMapType()
    {
        auto editor = GetEditor();
        if (editor is null) return null;
        return editor.PluginMapType;
    }

    bool InEditor()
    {
        return Setting_BlockVote_Enabled && GetMapType() !is null;
    }

    // The first folder of the inventory page, e.g. "RoadTech".
    string CategoryOf(const string &in page)
    {
        string normalized = page.Replace("\\", "/");
        auto parts = normalized.Split("/");
        for (uint i = 0; i < parts.Length; i++)
        {
            if (parts[i].Length > 0) return parts[i];
        }
        return "Other";
    }

    void LoadPalette()
    {
        palette.RemoveRange(0, palette.Length);
        categories.RemoveRange(0, categories.Length);
        auto mapType = GetMapType();
        if (mapType is null) return;
        for (uint i = 0; i < mapType.BlockModels.Length; i++)
        {
            auto info = mapType.BlockModels[i];
            if (info is null) continue;
            string page = info.PageName;
            // Blocks without an inventory page are internal (pillars, ...).
            if (page.Length == 0) continue;
            string category = CategoryOf(page);
            string name = info.Name;
            palette.InsertLast(BlockEntry(name, category));
            if (categories.Find(category) < 0) categories.InsertLast(category);
        }
        categories.SortAsc();
        DebugPrint("Block Vote: loaded " + palette.Length + " blocks in " + categories.Length + " categories.");
    }

    bool IsExcluded(const string &in category)
    {
        return Setting_BlockVote_ExcludedCategories.Split("|").Find(category) >= 0;
    }

    void SetExcluded(const string &in category, bool excluded)
    {
        auto list = Setting_BlockVote_ExcludedCategories.Split("|");
        int at = list.Find(category);
        if (excluded && at < 0) list.InsertLast(category);
        if (!excluded && at >= 0) list.RemoveAt(at);
        array<string> clean;
        for (uint i = 0; i < list.Length; i++)
        {
            if (list[i].Length > 0) clean.InsertLast(list[i]);
        }
        Setting_BlockVote_ExcludedCategories = Text::Join(clean, "|");
    }

    // A random block of an allowed category that is not in taken.
    BlockEntry@ RandomBlock(const array<string> &in taken)
    {
        array<BlockEntry@> pool;
        for (uint i = 0; i < palette.Length; i++)
        {
            auto b = palette[i];
            if (IsExcluded(b.category) || taken.Find(b.id) >= 0) continue;
            pool.InsertLast(b);
        }
        if (pool.Length == 0) return null;
        return pool[Math::Rand(0, pool.Length)];
    }

    // Puts a block on the editor cursor.
    bool SetCursor(const string &in id)
    {
        auto mapType = GetMapType();
        if (mapType is null) return false;
        auto info = mapType.GetBlockModelFromName(id);
        if (info is null)
        {
            DebugPrint("Block Vote: block " + id + " not found.");
            return false;
        }
        mapType.PlaceMode = CGameEditorPluginMap::EPlaceMode::Block;
        @mapType.CursorBlockModel = info;
        return true;
    }

    // ---------------------------------------------------------- random block

    void PickRandomBlock()
    {
        array<string> none;
        auto b = RandomBlock(none);
        if (b is null)
        {
            UI::ShowNotification("WheelGPT Block Vote", "No blocks left, allow more categories.");
            return;
        }
        SetCursor(b.id);
    }

    // ---------------------------------------------------------- rolling

    array<string> RolledIds()
    {
        array<string> ids;
        for (uint i = 0; i < rolled.Length; i++) ids.InsertLast(rolled[i].id);
        return ids;
    }

    void RollAll()
    {
        rolled.RemoveRange(0, rolled.Length);
        preshowQueue.RemoveRange(0, preshowQueue.Length);
        for (int i = 0; i < Setting_BlockVote_Options; i++)
        {
            auto b = RandomBlock(RolledIds());
            if (b is null) break;
            rolled.InsertLast(VoteOption(b.id, b.id));
            preshowQueue.InsertLast(i);
        }
        if (rolled.Length < 2)
        {
            UI::ShowNotification("WheelGPT Block Vote", "Not enough blocks, allow more categories.");
        }
        StartPreshow();
    }

    void RerollSlot(uint slot)
    {
        if (slot >= rolled.Length) return;
        auto b = RandomBlock(RolledIds());
        if (b is null)
        {
            UI::ShowNotification("WheelGPT Block Vote", "No other blocks left, allow more categories.");
            return;
        }
        @rolled[slot] = VoteOption(b.id, b.id);
        if (preshowQueue.Find(slot) < 0) preshowQueue.InsertLast(slot);
        StartPreshow();
    }

    void ClearRolled()
    {
        rolled.RemoveRange(0, rolled.Length);
        preshowQueue.RemoveRange(0, preshowQueue.Length);
    }

    // ---------------------------------------------------------- preshow

    void StartPreshow()
    {
        if (!preshowRunning) startnew(PreshowLoop);
    }

    void PreshowAll()
    {
        preshowQueue.RemoveRange(0, preshowQueue.Length);
        for (uint i = 0; i < rolled.Length; i++) preshowQueue.InsertLast(i);
        StartPreshow();
    }

    void PreshowLoop()
    {
        preshowRunning = true;
        while (preshowQueue.Length > 0)
        {
            int slot = preshowQueue[0];
            preshowQueue.RemoveAt(0);
            if (slot < 0 || uint(slot) >= rolled.Length) continue;
            preshowIndex = slot;
            SetCursor(rolled[slot].id);
            sleep(Setting_BlockVote_PreshowSeconds * 1000);
        }
        preshowIndex = -1;
        preshowRunning = false;
    }

    // ---------------------------------------------------------- server

    void ApplyRound(Json::Value@ round)
    {
        if (round is null || round.GetType() != Json::Type::Object)
        {
            running = false;
            return;
        }
        int id = round["id"];
        string state = round["state"];
        live.RemoveRange(0, live.Length);
        auto options = round["options"];
        for (uint i = 0; i < options.Length; i++)
        {
            string optionId = options[i]["id"];
            string name = options[i]["name"];
            auto o = VoteOption(optionId, name);
            o.votes = options[i]["votes"];
            live.InsertLast(o);
        }
        totalVotes = round["totalVotes"];
        remainingMs = uint(int(round["remainingMs"]));
        remainingAt = Time::Now;
        roundId = id;
        running = state == "running";

        if (running)
        {
            trackedRoundId = id;
            return;
        }
        if (id != trackedRoundId) return;
        trackedRoundId = -1;
        if (state == "finished" && round.HasKey("winner"))
        {
            int winner = round["winner"];
            if (winner >= 0 && uint(winner) < live.Length)
            {
                @pending = live[winner];
                UI::ShowNotification("WheelGPT Block Vote", "Chat picked: " + pending.name);
            }
        }
        else if (state == "cancelled")
        {
            UI::ShowNotification("WheelGPT Block Vote", "The vote was cancelled.");
        }
    }

    void Fetch()
    {
        if (Settings_Token.Length == 0)
        {
            status = "";
            return;
        }
        auto res = RequestJsonAsync(Net::HttpMethod::Get, "v1/plugin/block-vote");
        if (!res.Success() || res.body is null)
        {
            DebugPrint("Block Vote: fetch failed (" + res.code + ").");
            return;
        }
        string st = res.body["status"];
        status = st;
        if (res.body.HasKey("round")) ApplyRound(res.body["round"]);
        else running = false;
    }

    void StartVote()
    {
        if (busy || rolled.Length < 2) return;
        busy = true;
        Json::Value body = Json::Object();
        Json::Value options = Json::Array();
        for (uint i = 0; i < rolled.Length; i++)
        {
            Json::Value o = Json::Object();
            o["id"] = rolled[i].id;
            o["name"] = rolled[i].name;
            options.Add(o);
        }
        body["options"] = options;
        body["durationSeconds"] = Setting_BlockVote_Duration;
        auto res = RequestJsonAsync(Net::HttpMethod::Post, "v1/plugin/block-vote/rounds", body);
        busy = false;
        if (!res.Success())
        {
            UI::ShowNotification(Icons::ExclamationTriangle + " WheelGPT Block Vote", res.Detail(), UI::HSV(.1, .8, .8), 8000);
            fetchNow = true;
            return;
        }
        // A new vote replaces a pick that was never applied.
        @pending = null;
        ClearRolled();
        ApplyRound(res.body);
    }

    void CancelVote()
    {
        if (busy) return;
        busy = true;
        auto res = RequestJsonAsync(Net::HttpMethod::Post, "v1/plugin/block-vote/cancel");
        busy = false;
        if (!res.Success() && res.code != 404)
        {
            UI::ShowNotification(Icons::ExclamationTriangle + " WheelGPT Block Vote", res.Detail(), UI::HSV(.1, .8, .8));
        }
        fetchNow = true;
    }

    // ---------------------------------------------------------- winner

    void ApplyPending()
    {
        if (pending is null) return;
        if (SetCursor(pending.id))
        {
            UI::ShowNotification("WheelGPT Block Vote", "Selected the block chat picked: " + pending.name);
            @pending = null;
        }
    }

    // Safe to switch the cursor block: placing, not dragging, not testing,
    // no input for a moment.
    bool IsEditorIdle()
    {
        auto mapType = GetMapType();
        if (mapType is null || mapType.IsTesting) return false;
        if (mapType.EditMode != CGameEditorPluginMap::EditMode::Place) return false;
        switch (mapType.PlaceMode)
        {
            case CGameEditorPluginMap::EPlaceMode::Block:
            case CGameEditorPluginMap::EPlaceMode::GhostBlock:
            case CGameEditorPluginMap::EPlaceMode::FreeBlock:
            case CGameEditorPluginMap::EPlaceMode::Item:
            case CGameEditorPluginMap::EPlaceMode::Macroblock:
            case CGameEditorPluginMap::EPlaceMode::FreeMacroblock:
                break;
            default:
                return false;
        }
        if (UI::IsMouseDown(UI::MouseButton::Left) || UI::IsMouseDown(UI::MouseButton::Right)) return false;
        return Time::Now - lastInput >= IDLE_MS;
    }

    void TryAutoApply()
    {
        if (pending is null || preshowRunning) return;
        if (Setting_BlockVote_AutoSelect == BlockVoteAutoSelect::Always
            || (Setting_BlockVote_AutoSelect == BlockVoteAutoSelect::WhenIdle && IsEditorIdle()))
        {
            ApplyPending();
        }
    }

    // ---------------------------------------------------------- loop

    void Loop()
    {
        uint lastFetch = 0;
        while (true)
        {
            sleep(100);
            if (!InEditor()) continue;
            if (palette.Length == 0) LoadPalette();

            uint interval = running ? FETCH_RUNNING_MS : FETCH_IDLE_MS;
            if (fetchNow || Time::Now - lastFetch >= interval)
            {
                fetchNow = false;
                lastFetch = Time::Now;
                Fetch();
            }
            TryAutoApply();
        }
    }

    // ---------------------------------------------------------- input

    void TrackInput()
    {
        vec2 mouse = UI::GetMousePos();
        if (mouse.x != lastMouse.x || mouse.y != lastMouse.y
            || UI::IsMouseDown(UI::MouseButton::Left) || UI::IsMouseDown(UI::MouseButton::Right))
        {
            lastInput = Time::Now;
        }
        lastMouse = mouse;
    }

    UI::InputBlocking OnKey(bool down, VirtualKey key)
    {
        lastInput = Time::Now;
        if (down && key == Setting_BlockVote_ApplyKey && pending !is null && InEditor())
        {
            ApplyPending();
            return UI::InputBlocking::Block;
        }
        return UI::InputBlocking::DoNothing;
    }

    // ---------------------------------------------------------- texts

    string StatusMessage()
    {
        if (Settings_Token.Length == 0) return "Set your WheelGPT token in the plugin settings to start votes.";
        if (status == "missing_scope") return "WheelGPT needs permission to create polls. Connect Block Vote on wheelgpt.dev/dashboard.";
        if (status == "not_affiliate") return "Twitch polls are only available for Affiliates and Partners.";
        if (status == "unavailable") return "Block votes are not available on this WheelGPT server.";
        if (status == "") return "Checking WheelGPT ...";
        return "";
    }

    uint RemainingSeconds()
    {
        uint elapsed = Time::Now - remainingAt;
        if (elapsed >= remainingMs) return 0;
        return (remainingMs - elapsed + 999) / 1000;
    }

    string KeyName()
    {
        return tostring(Setting_BlockVote_ApplyKey);
    }

    // ---------------------------------------------------------- windows

    void RenderWindow()
    {
        if (!Setting_BlockVote_ShowWindow || !InEditor()) return;
        UI::SetNextWindowSize(380, 0, UI::Cond::FirstUseEver);
        if (!UI::Begin("WheelGPT Block Vote", Setting_BlockVote_ShowWindow, UI::WindowFlags::NoCollapse | UI::WindowFlags::AlwaysAutoResize))
        {
            UI::End();
            return;
        }

        // Random block, works without WheelGPT.
        UI::Text("Random block");
        if (UI::Button(Icons::Random + " Random block")) PickRandomBlock();
        UI::SameLine();
        UI::TextDisabled(palette.Length + " blocks");
        if (UI::CollapsingHeader("Categories"))
        {
            for (uint i = 0; i < categories.Length; i++)
            {
                bool allowed = !IsExcluded(categories[i]);
                bool next = UI::Checkbox(categories[i], allowed);
                if (next != allowed) SetExcluded(categories[i], !next);
            }
            if (UI::Button(Icons::Refresh + " Reload blocks")) LoadPalette();
        }

        UI::Separator();
        UI::Text("Chat vote");
        string reason = StatusMessage();
        bool ready = reason.Length == 0;

        if (pending !is null)
        {
            UI::Text("\\$0f0Chat picked: \\$z" + pending.name);
            if (UI::Button(Icons::Check + " Apply (" + KeyName() + ")")) ApplyPending();
            UI::SameLine();
            if (UI::Button(Icons::Times + " Dismiss")) @pending = null;
        }

        if (running)
        {
            UI::Text("Vote running, " + RemainingSeconds() + "s left, " + totalVotes + " votes");
            RenderTally();
            UI::BeginDisabled(busy);
            if (UI::Button(Icons::Times + " Cancel vote")) startnew(CancelVote);
            UI::EndDisabled();
        }
        else
        {
            Setting_BlockVote_Options = UI::SliderInt("Blocks", Setting_BlockVote_Options, 2, 5);
            Setting_BlockVote_Duration = UI::SliderInt("Seconds", Setting_BlockVote_Duration, 15, 300);

            if (UI::Button(Icons::Random + (rolled.Length == 0 ? " Randomize" : " Reroll all"))) RollAll();
            if (rolled.Length > 0)
            {
                UI::SameLine();
                UI::BeginDisabled(preshowRunning);
                if (UI::Button(Icons::Eye + " Preshow")) PreshowAll();
                UI::EndDisabled();
                UI::SameLine();
                if (UI::Button(Icons::Times + " Clear")) ClearRolled();
            }
            for (uint i = 0; i < rolled.Length; i++)
            {
                if (UI::Button(Icons::Random + "##reroll" + i)) RerollSlot(i);
                UI::SameLine();
                string marker = int(i) == preshowIndex ? "\\$ff0" + Icons::Eye + " " : "";
                UI::Text(marker + (i + 1) + "  " + rolled[i].name);
            }

            if (!ready) UI::TextWrapped("\\$f80" + reason);
            UI::BeginDisabled(!ready || busy || rolled.Length < 2);
            if (UI::Button(Icons::Play + " Start vote (" + Setting_BlockVote_Duration + "s)")) startnew(StartVote);
            UI::EndDisabled();
        }
        UI::End();
    }

    void RenderTally()
    {
        for (uint i = 0; i < live.Length; i++)
        {
            float fraction = totalVotes > 0 ? float(live[i].votes) / float(totalVotes) : 0.0f;
            UI::ProgressBar(fraction, vec2(-1, 0), (i + 1) + "  " + live[i].name + "  (" + live[i].votes + ")");
        }
    }

    // The on-screen overlay viewers see on stream.
    void RenderOverlay()
    {
        if (!Setting_BlockVote_ShowOverlay || !InEditor()) return;
        bool show = preshowIndex >= 0 || running || pending !is null || rolled.Length > 0;
        if (!show) return;

        UI::SetNextWindowPos(40, 200, UI::Cond::FirstUseEver);
        int flags = UI::WindowFlags::NoTitleBar | UI::WindowFlags::AlwaysAutoResize | UI::WindowFlags::NoCollapse
            | UI::WindowFlags::NoFocusOnAppearing | UI::WindowFlags::NoDocking;
        if (UI::Begin("WheelGPT Block Vote##overlay", flags))
        {
            UI::PushFontSize(20);
            if (pending !is null)
            {
                UI::Text(Icons::Trophy + " Chat picked: \\$0f0" + pending.name);
                UI::PopFontSize();
                UI::TextDisabled("Applied when you are idle, or press " + KeyName());
                UI::PushFontSize(20);
            }
            else if (running)
            {
                UI::Text(Icons::Twitch + " Vote for the next block!  \\$aaa" + RemainingSeconds() + "s");
                UI::PopFontSize();
                RenderTally();
                UI::PushFontSize(20);
            }
            else if (preshowIndex >= 0 && uint(preshowIndex) < rolled.Length)
            {
                UI::Text("Option " + (preshowIndex + 1) + "/" + rolled.Length + "  \\$ff0" + rolled[preshowIndex].name);
            }
            else
            {
                UI::Text("Next block candidates");
                UI::PopFontSize();
                for (uint i = 0; i < rolled.Length; i++) UI::Text((i + 1) + "  " + rolled[i].name);
                UI::PushFontSize(20);
            }
            UI::PopFontSize();
        }
        UI::End();
    }
}

// ---------------------------------------------------------- callbacks

void RenderMenu()
{
    if (!Setting_BlockVote_Enabled) return;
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
    BlockVote::RenderOverlay();
}

UI::InputBlocking OnKeyPress(bool down, VirtualKey key)
{
    return BlockVote::OnKey(down, key);
}
