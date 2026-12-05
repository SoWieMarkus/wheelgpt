[Setting category="Info" name="Token" password description="Get your token on https://wheelgpt.dev/"]
string Settings_Token = "";

[Setting category="Info" name="Send PBs to WheelGPT" description="Enables sending your personal bests to WheelGPT. This triggers an event that publishes your PB in your Twitch chat."]
bool Setting_EnablePBs = true;

[Setting category="Info" name="Send Map to WheelGPT" description="Enables sending your current map to WheelGPT. Your Twitch Viewers can use !map to get your current map." ]
bool Setting_EnableMaps = true;

[Setting category="Info" name="Send Room to WheelGPT" description="Enables sending your current room to WheelGPT. Your Twitch Viewers can use !room to get your current room." ]
bool Setting_EnableRooms = true;

[Setting category="Block Vote" name="Enable Block Vote" description="Off by default. Shows the Block Vote window in the map editor: pick a random block, or let your Twitch viewers vote on the next block in a Twitch poll."]
bool Setting_BlockVote_Enabled = false;

[Setting category="Block Vote" name="Show window" description="Show the Block Vote window while you are in the editor. Also toggled in the Openplanet menu: Plugins > WheelGPT Block Vote."]
bool Setting_BlockVote_ShowWindow = true;

[Setting category="Block Vote" name="Auto-select winner" description="Puts the winning block on your cursor as soon as the vote ends. Off: select it yourself with the Select button."]
bool Setting_BlockVote_AutoSelectWinner = true;

// Changed in the window (gear button), so not listed in the settings.
[Setting hidden]
int Setting_BlockVote_Options = 4;

[Setting hidden]
int Setting_BlockVote_Duration = 60;

[Setting hidden]
bool Setting_BlockVote_AutoPreshow = true;

[Setting hidden]
int Setting_BlockVote_PreshowSeconds = 3;

[Setting hidden]
string Setting_BlockVote_ExcludedCategories = "";

// The vote the plugin saw running and has not seen end yet, -1 for none. Kept over a game restart, so the winner still shows up afterwards.
[Setting hidden]
int Setting_BlockVote_RunningPollId = -1;

[Setting category="Dev" name="Debug Mode" description="Enables additional debug output in the console."]
bool Setting_DebugMode = false;

[Setting category="Dev" name="Test Local" description="If enabled, the backend URL will be set to http://localhost:8080/api/."]
bool Setting_TestLocal = false;

[Setting category="Dev" name="Retries for Map" min=0 max=10 description="The number of retries for sending the map to the backend. If set to 0, no retries will be made."]
int Setting_RetriesMap = 5;

[Setting category="Dev" name="Retries for PB" min=0 max=10 description="The number of retries for sending the personal best to the backend. If set to 0, no retries will be made."]
int Setting_RetriesPB = 5;

[Setting category="Dev" name="Retries for Room" min=0 max=10 description="The number of retries for sending the room to the backend. If set to 0, no retries will be made."]
int Setting_RetriesRoom = 5;

[Setting category="Dev" name="Backend" description="The URL of the backend API. This is only relevant if you are hosting your own WheelGPT instance."]
string Setting_Backend_Url = "https://wheelgpt.dev/api/";