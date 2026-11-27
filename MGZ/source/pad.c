#include "pad.h"
#include <sysutil/sysutil.h>
#include <sys/systime.h>

unsigned temp_pad=0, new_pad = 0, old_pad = 0;

padInfo padinfo;
padData paddata;
int pad_alive=0;

int rumble1_on  = 0;
int rumble2_on  = 0;
int last_rumble = 0;

unsigned ps3pad_read()
{
    int n;

    padActParam actparam;

    pad_alive = 0;

    sysUtilCheckCallback();

    ioPadGetInfo(&padinfo);

    for(n = 0; n < MAX_PADS; n++) {
            
        if(padinfo.status[n])  {
                    
            ioPadGetData(n, &paddata);
            pad_alive = 1;
            // no new data from the pad this frame (len 0 : the pad sends only changes) : everything as it was, the
            // buttons AND the sticks (read as all let go : a held button looked let go and pressed again, R3 held for
            // the coverflow's box back changed the view ; a stick held still read as centred : the coverflow moved one
            // game and stopped)
            static padData last_data;
            static int last_ok = 0;
            if(paddata.len == 0) {
                if(last_ok) { paddata = last_data; paddata.len = 0; }
                old_pad = temp_pad;
            } else {
                last_data = paddata; last_ok = 1;
                old_pad = (paddata.button[2] << 8) | (paddata.button[3] & 0xff);
            }
            
			break;        
        }
    }

		
    if(!pad_alive) old_pad = 0;
    else {
        actparam.small_motor = 0;
		actparam.large_motor = 0;
        
        if(rumble1_on) {
            
			actparam.large_motor = 255;
              
            rumble1_on++;
          
            if(rumble1_on > 15) rumble1_on = 0;
          
        }

        if(rumble2_on) {
           
            actparam.small_motor = 1;

            rumble2_on++;

            if(rumble2_on > 10) rumble2_on = 0;
        }

        last_rumble = n;

        ioPadSetActDirect(n, &actparam);
    }
	
	new_pad = old_pad & (~temp_pad);
	temp_pad = old_pad;
	
	return old_pad;
}
