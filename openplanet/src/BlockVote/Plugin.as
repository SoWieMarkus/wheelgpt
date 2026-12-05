namespace BlockVote
{
    void Loop()
    {
        uint lastFetch = 0;
        bool wasInEditor = false;
        while (true)
        {
            sleep(LOOP_INTERVAL_MS);
            // This part of the plugin is only active if the user is in the editor.
            if (!Editor::IsOpen())
            {
                wasInEditor = false;
                continue;
            }

            // With the new environments that trackmania added - idk some time ago :D  - we now need to recheck and reload all the possible blocks whenever we enter the editor again.
            // This is needed because not every environment contains the same blocks. So if the user was building a stadium map, closes the editor, and then opens a the editor with the canyon environment, some blocks may not exist anymor and vice versa obv.
            if (!wasInEditor)
            {
                wasInEditor = true;
                // Status, and a vote that may already run (plugin reloaded).
                Poll::fetchNow = true;
                Preview::Stop();
                Candidates::Clear();
                @Inventory::lastRandom = null;
                Inventory::Load();
            }
            else if (Inventory::blocks.Length == 0)
            {
                Inventory::Load();
            }

            if (Poll::IsRunning() && Time::Now - lastFetch >= FETCH_RUNNING_MS)
            {
                Poll::fetchNow = true;
            }

            if (Poll::fetchNow)
            {
                Poll::fetchNow = false;
                lastFetch = Time::Now;
                Poll::Fetch();
            }
            Winner::TryAutoApply();
        }
    }
}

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
    BlockVote::Window::Render();
}

void OnSettingsChanged()
{
    // If the user updated the token or something else we trigger a new fetch to the WheelGPT backend to check if the new token now is valid.
    BlockVote::Poll::fetchNow = true;
}
